package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL25dict_foreign_error_reportP8_IO_FILEP14dict_foreign_tPKc(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int64
	_ = v81
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int64
	_ = v97
	var v102 int32
	_ = v102
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v113 int64
	_ = v113
	v4 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(48)
	m.G0 = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = int64(0)
	v19 = F___pthread_mutex_lock(m, int32(27616828))
	mBase = m.M
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v21 = m.G0
	v23 = v21 - int32(16)
	m.G0 = v23
	F_rewind(m, l0)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		v77 = v4
		v78 = v4
		v80 = int32(m.ExcTag)
		v81 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v12
		if v78 < int32(0) {
			v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
			if v77 == int32(0) {
			} else {
				v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
				if v90 == int32(0) {
				} else {
					v94 = F_malloc_usable_size(m, v77)
					mBase = m.M
					v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
				}
			}
			F_dlfree(m, v77)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v80)
			m.ExcVals[0] = uint64(v81)
			m.ExcPending = 1
		}
		return
	} else {
		F__Z18ut_print_timestampP8_IO_FILE(m, l0)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			v77 = v4
			v78 = v4
			v80 = int32(m.ExcTag)
			v81 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v12
			if v78 < int32(0) {
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
				if v77 == int32(0) {
				} else {
					v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v90 == int32(0) {
					} else {
						v94 = F_malloc_usable_size(m, v77)
						mBase = m.M
						v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
					}
				}
				F_dlfree(m, v77)
				mBase = m.M
			} else {
			}
			{
				m.ExcTag = uint32(v80)
				m.ExcVals[0] = uint64(v81)
				m.ExcPending = 1
			}
			return
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v20
			v31 = F_fprintf(m, l0, int32(8945343), v23)
			mBase = m.M
			v32 = m.ExcPending
			if v32 != 0 {
				v77 = v4
				v78 = v4
				v80 = int32(m.ExcTag)
				v81 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v12
				if v78 < int32(0) {
					v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
					if v77 == int32(0) {
					} else {
						v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
						if v90 == int32(0) {
						} else {
							v94 = F_malloc_usable_size(m, v77)
							mBase = m.M
							v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
						}
					}
					F_dlfree(m, v77)
					mBase = m.M
				} else {
				}
				{
					m.ExcTag = uint32(v80)
					m.ExcVals[0] = uint64(v81)
					m.ExcPending = 1
				}
				return
			} else {
				m.G0 = v23 + int32(16)
				v36 = F_fputs(m, l2, l0)
				mBase = m.M
				v37 = m.ExcPending
				if v37 != 0 {
					v77 = v4
					v78 = v4
					v80 = int32(m.ExcTag)
					v81 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v12
					if v78 < int32(0) {
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
						if v77 == int32(0) {
						} else {
							v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v90 == int32(0) {
							} else {
								v94 = F_malloc_usable_size(m, v77)
								mBase = m.M
								v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
							}
						}
						F_dlfree(m, v77)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v80)
						m.ExcVals[0] = uint64(v81)
						m.ExcPending = 1
					}
					return
				} else {
					v41 = F_fwrite(m, int32(8945271), int32(13), int32(1), l0)
					mBase = m.M
					v42 = m.ExcPending
					if v42 != 0 {
						v77 = v4
						v78 = v4
						v80 = int32(m.ExcTag)
						v81 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						if v78 < int32(0) {
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
							if v77 == int32(0) {
							} else {
								v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
								if v90 == int32(0) {
								} else {
									v94 = F_malloc_usable_size(m, v77)
									mBase = m.M
									v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
								}
							}
							F_dlfree(m, v77)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v80)
							m.ExcVals[0] = uint64(v81)
							m.ExcPending = 1
						}
						return
					} else {
						F__Z47dict_print_info_on_foreign_key_in_create_formatPK5trx_tPK14dict_foreign_tb(m, v12+int32(20), int32(0), l1, int32(1))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							v77 = v4
							v78 = v4
							v80 = int32(m.ExcTag)
							v81 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v12
							if v78 < int32(0) {
								v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
								if v77 == int32(0) {
								} else {
									v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v90 == int32(0) {
									} else {
										v94 = F_malloc_usable_size(m, v77)
										mBase = m.M
										v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
									}
								}
								F_dlfree(m, v77)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v80)
								m.ExcVals[0] = uint64(v81)
								m.ExcPending = 1
							}
							return
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 28, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4))) = v49
							v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 20, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 32, 8))) = v51
							v53 = base.I32_wrap_i64(v51)
							v56 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 43, 1))))
							if v56 < int32(0) {
								v59 = v53
							} else {
								v59 = v12 + int32(32)
							}
							v60 = F_fputs(m, v59, l0)
							mBase = m.M
							v61 = m.ExcPending
							if v61 != 0 {
								v77 = v53
								v78 = v56
								v80 = int32(m.ExcTag)
								v81 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v12
								if v78 < int32(0) {
									v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
									if v77 == int32(0) {
									} else {
										v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
										if v90 == int32(0) {
										} else {
											v94 = F_malloc_usable_size(m, v77)
											mBase = m.M
											v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
										}
									}
									F_dlfree(m, v77)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v80)
									m.ExcVals[0] = uint64(v81)
									m.ExcPending = 1
								}
								return
							} else {
								F_fputc(m, int32(10), l0)
								mBase = m.M
								v64 = m.ExcPending
								if v64 != 0 {
									v77 = v53
									v78 = v56
									v80 = int32(m.ExcTag)
									v81 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v12
									if v78 < int32(0) {
										v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
										if v77 == int32(0) {
										} else {
											v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
											if v90 == int32(0) {
											} else {
												v94 = F_malloc_usable_size(m, v77)
												mBase = m.M
												v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
											}
										}
										F_dlfree(m, v77)
										mBase = m.M
									} else {
									}
									{
										m.ExcTag = uint32(v80)
										m.ExcVals[0] = uint64(v81)
										m.ExcPending = 1
									}
									return
								} else {
									v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
									if v65 != 0 {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 12, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v66
										v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18754364, 0, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v69
										v72 = F_fprintf(m, l0, int32(8934679), v12)
										mBase = m.M
										v73 = m.ExcPending
										if v73 != 0 {
											v77 = v53
											v78 = v56
											v80 = int32(m.ExcTag)
											v81 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v12
											if v78 < int32(0) {
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
												if v77 == int32(0) {
												} else {
													v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v90 == int32(0) {
													} else {
														v94 = F_malloc_usable_size(m, v77)
														mBase = m.M
														v97 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v94))
													}
												}
												F_dlfree(m, v77)
												mBase = m.M
											} else {
											}
											{
												m.ExcTag = uint32(v80)
												m.ExcVals[0] = uint64(v81)
												m.ExcPending = 1
											}
											return
										} else {
											v75 = F___pthread_mutex_unlock(m, int32(27616828))
											mBase = m.M
											if v56 < int32(0) {
												v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
												if v53 == int32(0) {
												} else {
													v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
													if v106 == int32(0) {
													} else {
														v110 = F_malloc_usable_size(m, v53)
														mBase = m.M
														v113 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v110))
													}
												}
												F_dlfree(m, v53)
												mBase = m.M
											} else {
											}
											m.G0 = v12 + int32(48)
											return
										}
									} else {
										v75 = F___pthread_mutex_unlock(m, int32(27616828))
										mBase = m.M
										if v56 < int32(0) {
											v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 40, 4)))
											if v53 == int32(0) {
											} else {
												v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
												if v106 == int32(0) {
												} else {
													v110 = F_malloc_usable_size(m, v53)
													mBase = m.M
													v113 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v110))
												}
											}
											F_dlfree(m, v53)
											mBase = m.M
										} else {
										}
										m.G0 = v12 + int32(48)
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
func F__ZL25i_s_sys_fields_fill_tableP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v32 int32
	_ = v32
	var v33 int64
	_ = v33
	var v35, v35__h uint64
	_, _ = v35, v35__h
	var v45 int32
	_ = v45
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v144 int32
	_ = v144
	var v151 int64
	_ = v151
	var v155 int32
	_ = v155
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v165 int64
	_ = v165
	var v167 int64
	_ = v167
	var v169 int64
	_ = v169
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v176 int64
	_ = v176
	var v178 int64
	_ = v178
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int64
	_ = v212
	var v213 int64
	_ = v213
	var v215 int64
	_ = v215
	var v217 int64
	_ = v217
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v224 int64
	_ = v224
	var v226 int64
	_ = v226
	var v253 int32
	_ = v253
	var v254 int32
	_ = v254
	var v264 int32
	_ = v264
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v270 int32
	_ = v270
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v281 int32
	_ = v281
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v305 int32
	_ = v305
	var v309 int32
	_ = v309
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v318 int32
	_ = v318
	var v320 int32
	_ = v320
	var v331 int64
	_ = v331
	var v332 int32
	_ = v332
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v335 int64
	_ = v335
	var v337 int32
	_ = v337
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
	var v343 int32
	_ = v343
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v350 int32
	_ = v350
	var v352 int32
	_ = v352
	var v353 int32
	_ = v353
	var v356 int32
	_ = v356
	var v358 int32
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v369 int32
	_ = v369
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int64
	_ = v382
	var v388 int32
	_ = v388
	var v392 int64
	_ = v392
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v397 int32
	_ = v397
	var v402 int32
	_ = v402
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v424 int32
	_ = v424
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v446 int32
	_ = v446
	var v448 int32
	_ = v448
	var v462 int32
	_ = v462
	var v466 int32
	_ = v466
	var v470 int32
	_ = v470
	var v473 int64
	_ = v473
	var v476 int32
	_ = v476
	var v495 int32
	_ = v495
	var v498 int32
	_ = v498
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v530 int32
	_ = v530
	var v533 int32
	_ = v533
	var v537 int32
	_ = v537
	var v539 int32
	_ = v539
	var v543 int32
	_ = v543
	var v547 int32
	_ = v547
	var v553 int32
	_ = v553
	var v556 int32
	_ = v556
	var v557 int32
	_ = v557
	var v571 int32
	_ = v571
	var v572 int64
	_ = v572
	var v576 int32
	_ = v576
	var v583 int32
	_ = v583
	v4 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(880)
	m.G0 = v16
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27744382, 0, 1))))
	if v19 == v4 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v16 + int32(880)
	return v583
L2:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 4))) = v22
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8682754), v16+int32(16))
	mBase = m.M
	v32 = m.ExcPending
	if v32 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v33 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 808, 8))) = v33
	v35, v35__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v16, int32(792), v35, v35__h)
	base.Simd_p_v128_store(m, v16, int32(776), v35, v35__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 824, 8))) = v33
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 816, 8))) = int64(34359738368)
	v45 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 832, 4))) = v45
	base.Simd_p_v128_store(m, v16, int32(840), v35, v35__h)
	base.Simd_p_v128_store(m, v16, int32(856), v35, v35__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 872, 4))) = v45
	v56 = v16 + int32(56)
	v57 = F__Z10thd_to_trxPK3THD(m, l0)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L5
	} else {
		goto L7
	}
L5:
	;
	return int32(0)
L6:
	;
	v583 = v4
	goto L1
L7:
	;
	v59 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4))) = v59
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 160, 4))) = v59
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 12, 4))) = v57
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 20, 4))) = v16 + int32(88)
	v73 = v16 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 176, 4))) = v73
	v76 = v16 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = v76
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 4))) = v73
	goto L8
L8:
	;
	goto L10
L9:
	;
	v583 = v426
	goto L1
L10:
	;
	v80 = int32(0)
	v83 = F__Z26mem_heap_create_block_funcP16mem_block_info_tmm(m, v80, int32(1000), v80)
	mBase = m.M
	v84 = m.ExcPending
	if v84 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v571 = int32(m.ExcTag)
	v572 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v16
	F__ZN5mtr_tD2Ev(m, v56)
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L5
	} else {
		goto L135
	}
L13:
	;
	if v83 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 20, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 12, 8))) = int64(16)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4))) = v83
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 4, 4))) = v83
	goto L16
L15:
	;
	goto L16
L16:
	;
	v93 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 160, 4))) = v93
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 2))) = uint16(v93)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v93
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 712, 4))) = v93
	v110 = v16 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 176, 4))) = v110
	v113 = v16 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = v113
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 4))) = v110
	v117 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))))
	v119 = v117 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))) = uint8(v119)
	goto L17
L17:
	;
	goto L18
L18:
	;
	v123 = int32(0)
	v127 = base.AtomicRmwCmpxchg32(m, int32(18739648), v123, v123, int32(2147483647))
	goto L22
L19:
	;
	if v127 != 0 {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	goto L19
L22:
	;
	goto L24
L24:
	;
	goto L21
L25:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L12
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739708, 0, 4)))
	v138 = F__Z21dict_startscan_systemP10btr_pcur_tP5mtr_tP12dict_table_t(m, v16+int32(776), v56, v137)
	mBase = m.M
	v139 = m.ExcPending
	if v139 != 0 {
		goto L12
	} else {
		goto L29
	}
L28:
	;
	goto L27
L29:
	;
	v144 = v138
	v151 = int64(0)
	goto L30
L30:
	;
	if v144 != 0 {
		goto L36
	} else {
		goto L37
	}
L32:
	;
	if v495 == v83 {
		goto L118
	} else {
		goto L119
	}
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 36, 0, 4))) = v396
	v495 = int32(0)
	v498 = v396
	goto L32
L34:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
	if v432 != 0 {
		goto L106
	} else {
		goto L107
	}
L35:
	;
	if v210 == int32(0) {
		goto L75
	} else {
		goto L76
	}
L36:
	;
	v155 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v155
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 8))) = int64(0)
	v161 = m.G0
	v163 = v161 - int32(16)
	m.G0 = v163
	v165 = int64(56)
	v167 = int64(65280)
	v169 = int64(40)
	v172 = int64(16711680)
	v174 = int64(24)
	v176 = int64(4278190080)
	v178 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 0, 8))) = v151<<(uint(v165)%64) | v151&v167<<(uint(v169)%64) | (v151&v172<<(uint(v174)%64) | v151&v176<<(uint(v178)%64)) | (int64(base.Ui64(v151)>>(uint(v178)%64))&v176 | int64(base.Ui64(v151)>>(uint(v174)%64))&v172 | (int64(base.Ui64(v151)>>(uint(v169)%64))&v167 | int64(base.Ui64(v151)>>(uint(v165)%64))))
	v210 = F__ZL19dict_load_field_lowPhbP12dict_index_tP12dict_field_tPmS_P16mem_block_info_tP5mtr_tPKh(m, v163+int32(8), v155, v155, v16+int32(24), v16+int32(52), v163, v83, v155, v144)
	mBase = m.M
	v211 = m.ExcPending
	if v211 != 0 {
		goto L12
	} else {
		goto L39
	}
L37:
	;
	goto L38
L38:
	;
	F__ZN5mtr_t6commitEv(m, v56)
	mBase = m.M
	v291 = m.ExcPending
	if v291 != 0 {
		goto L12
	} else {
		goto L57
	}
L39:
	;
	v212 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 8, 8)))
	v213 = int64(56)
	v215 = int64(65280)
	v217 = int64(40)
	v220 = int64(16711680)
	v222 = int64(24)
	v224 = int64(4278190080)
	v226 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16+int32(40))), 0, 8))) = v212<<(uint(v213)%64) | v212&v215<<(uint(v217)%64) | (v212&v220<<(uint(v222)%64) | v212&v224<<(uint(v226)%64)) | (int64(base.Ui64(v212)>>(uint(v226)%64))&v224 | int64(base.Ui64(v212)>>(uint(v222)%64))&v220 | (int64(base.Ui64(v212)>>(uint(v217)%64))&v215 | int64(base.Ui64(v212)>>(uint(v213)%64))))
	m.G0 = v163 + int32(16)
	F__ZN5mtr_t6commitEv(m, v56)
	mBase = m.M
	v253 = m.ExcPending
	if v253 != 0 {
		goto L12
	} else {
		goto L40
	}
L40:
	;
	goto L41
L41:
	;
	v254 = int32(18739648)
	goto L45
L44:
	;
	goto L35
L45:
	;
	v264 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v266 = int32(1)
	v270 = v265 & int32(2147483647)
	if v270 != v266 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	if v277 != 0 {
		goto L54
	} else {
		goto L55
	}
L47:
	;
	v273 = v265 - v266
	goto L49
L48:
	;
	v273 = int32(0)
	goto L49
L49:
	;
	if v270 != int32(2147483647) {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v277 = v273
	goto L52
L51:
	;
	v277 = int32(0)
	goto L52
L52:
	;
	v279 = base.AtomicRmwCmpxchg32(m, v254, int32(0), v265, v277)
	if v279 != v265 {
		goto L45
	} else {
		goto L53
	}
L53:
	;
	goto L46
L54:
	;
	goto L44
L55:
	;
	v281 = int32(0)
	if base.B2i32(v264 == v281)&base.B2i32(v281 <= v265) != 0 {
		goto L54
	} else {
		goto L56
	}
L56:
	;
	F___wasilibc_futex_wake_wasix(m, v254, v270)
	mBase = m.M
	goto L54
L57:
	;
	goto L58
L58:
	;
	v293 = int32(18739648)
	goto L62
L61:
	;
	v426 = int32(0)
	goto L34
L62:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v305 = int32(1)
	v309 = v304 & int32(2147483647)
	if v309 != v305 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	if v316 != 0 {
		goto L71
	} else {
		goto L72
	}
L64:
	;
	v312 = v304 - v305
	goto L66
L65:
	;
	v312 = int32(0)
	goto L66
L66:
	;
	if v309 != int32(2147483647) {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v316 = v312
	goto L69
L68:
	;
	v316 = int32(0)
	goto L69
L69:
	;
	v318 = base.AtomicRmwCmpxchg32(m, v293, int32(0), v304, v316)
	if v318 != v304 {
		goto L62
	} else {
		goto L70
	}
L70:
	;
	goto L63
L71:
	;
	goto L61
L72:
	;
	v320 = int32(0)
	if base.B2i32(v303 == v320)&base.B2i32(v320 <= v304) != 0 {
		goto L71
	} else {
		goto L73
	}
L73:
	;
	F___wasilibc_futex_wake_wasix(m, v293, v309)
	mBase = m.M
	goto L71
L74:
	;
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83+int32(40))), 0, 4)))
	v396 = v83 + v395
	v397 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 4)))
	if v397 == int32(0) {
		goto L33
	} else {
		goto L98
	}
L75:
	;
	v331 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 52, 4))))
	v332 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v332)), 116, 4)))
	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 0, 4)))
	v335 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 4)))
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v337)), 72, 4)))
	v339 = m.T0[v338].(func(*base.Module, int32, int64, int32) int32)(m, v334, v335, int32(1))
	mBase = m.M
	v340 = m.ExcPending
	if v340 != 0 {
		goto L12
	} else {
		goto L80
	}
L76:
	;
	goto L77
L77:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v210
	F__Z19push_warning_printfP3THDN21Sql_state_errno_level18enum_warning_levelEjPKcz(m, l0, int32(1), int32(1012), int32(8519065), v16)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L12
	} else {
		goto L97
	}
L78:
	;
	v382 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 40, 8)))
	v392 = v382
	goto L74
L79:
	;
	v378 = F_thd_kill_level(m, l0)
	mBase = m.M
	v379 = m.ExcPending
	if v379 != 0 {
		goto L12
	} else {
		goto L96
	}
L80:
	;
	if v339 != 0 {
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v341 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 4, 4)))
	v342 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 8, 4)))
	v343 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
	if v343 == int32(0) {
		goto L83
	} else {
		goto L84
	}
L82:
	;
	v365 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v333)), 8, 4)))
	v367 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v365)), 0, 4)))
	v368 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 72, 4)))
	v369 = m.T0[v368].(func(*base.Module, int32, int64, int32) int32)(m, v365, v331, int32(1))
	mBase = m.M
	v370 = m.ExcPending
	if v370 != 0 {
		goto L12
	} else {
		goto L92
	}
L83:
	;
	if v342 == int32(0) {
		goto L82
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	if v342 != 0 {
		goto L87
	} else {
		goto L88
	}
L86:
	;
	v348 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))))
	v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 102, 1))))
	v350 = v348 | v349
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))) = uint8(v350)
	goto L82
L87:
	;
	v352 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))))
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 102, 1))))
	v356 = v352 & (v353 ^ int32(-1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v342)), 0, 1))) = uint8(v356)
	goto L89
L88:
	;
	goto L89
L89:
	;
	v358 = F_strlen(m, v343)
	mBase = m.M
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27403928, 0, 4)))
	v361 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 4)))
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v361)), 48, 4)))
	v363 = m.T0[v362].(func(*base.Module, int32, int32, int32, int32) int32)(m, v341, v343, v358, v360)
	mBase = m.M
	v364 = m.ExcPending
	if v364 != 0 {
		goto L12
	} else {
		goto L90
	}
L90:
	;
	if v363 != 0 {
		goto L79
	} else {
		goto L91
	}
L91:
	;
	goto L82
L92:
	;
	if v369 != 0 {
		goto L79
	} else {
		goto L93
	}
L93:
	;
	v371 = F__Z25schema_table_store_recordP3THDP5TABLE(m, l0, v332)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L12
	} else {
		goto L94
	}
L94:
	;
	if v371 == int32(0) {
		goto L78
	} else {
		goto L95
	}
L95:
	;
	goto L79
L96:
	;
	v426 = base.B2i32(v378 == int32(0))
	goto L34
L97:
	;
	v392 = v151
	goto L74
L98:
	;
	v402 = v397
	goto L99
L99:
	;
	if base.Ui32(v396) < base.Ui32(v402) {
		goto L101
	} else {
		goto L102
	}
L100:
	;
	goto L33
L101:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v83, v402)
	mBase = m.M
	v424 = m.ExcPending
	if v424 != 0 {
		goto L12
	} else {
		goto L104
	}
L102:
	;
	v415 = v402 + int32(36)
	v416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4)))
	if base.Ui32(v402+v416) < base.Ui32(v396) {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	v419 = v396 - v402
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v415)), 0, 4))) = v419
	v495 = v402
	v498 = v419
	goto L32
L104:
	;
	if v422 != 0 {
		v402 = v422
		goto L99
	} else {
		goto L105
	}
L105:
	;
	goto L100
L106:
	;
	v435 = v432
	goto L109
L107:
	;
	goto L108
L108:
	;
	v462 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 868, 4)))
	if v462 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L109:
	;
	v446 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v435)), 16, 4)))
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v83, v435)
	mBase = m.M
	v448 = m.ExcPending
	if v448 != 0 {
		goto L12
	} else {
		goto L111
	}
L110:
	;
	goto L108
L111:
	;
	if v446 != 0 {
		v435 = v446
		goto L109
	} else {
		goto L112
	}
L112:
	;
	goto L110
L113:
	;
	F__ZN5mtr_tD2Ev(m, v56)
	mBase = m.M
	v476 = m.ExcPending
	if v476 != 0 {
		goto L12
	} else {
		goto L117
	}
L114:
	;
	F_dlfree(m, v462)
	mBase = m.M
	goto L113
L115:
	;
	v466 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v466 == int32(0) {
		goto L114
	} else {
		goto L116
	}
L116:
	;
	v470 = F_malloc_usable_size(m, v462)
	mBase = m.M
	v473 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v470))
	goto L114
L117:
	;
	goto L9
L118:
	;
	v513 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 688, 4))) = v513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 160, 4))) = v513
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 4, 2))) = uint16(v513)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = v513
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 16, 4))) = v513
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 712, 4))) = v513
	v530 = v16 + int32(220)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 176, 4))) = v530
	v533 = v16 + int32(228)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 168, 4))) = v533
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 164, 4))) = v533
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 172, 4))) = v530
	v537 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))))
	v539 = v537 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 6, 1))) = uint8(v539)
	goto L122
L119:
	;
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v495+int32(40))), 0, 4)))
	if v498 != v509 {
		goto L118
	} else {
		goto L120
	}
L120:
	;
	F__Z19mem_heap_block_freeP16mem_block_info_tS0_(m, v83, v495)
	mBase = m.M
	v512 = m.ExcPending
	if v512 != 0 {
		goto L12
	} else {
		goto L121
	}
L121:
	;
	goto L118
L122:
	;
	goto L123
L123:
	;
	v543 = int32(0)
	v547 = base.AtomicRmwCmpxchg32(m, int32(18739648), v543, v543, int32(2147483647))
	goto L127
L124:
	;
	if v547 != 0 {
		goto L130
	} else {
		goto L131
	}
L126:
	;
	goto L124
L127:
	;
	goto L129
L129:
	;
	goto L126
L130:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v553 = m.ExcPending
	if v553 != 0 {
		goto L12
	} else {
		goto L133
	}
L131:
	;
	goto L132
L132:
	;
	v556 = F__Z19dict_getnext_systemP10btr_pcur_tP5mtr_t(m, v16+int32(776), v56)
	mBase = m.M
	v557 = m.ExcPending
	if v557 != 0 {
		goto L12
	} else {
		goto L134
	}
L133:
	;
	goto L132
L134:
	;
	v144 = v556
	v151 = v392
	goto L30
L135:
	;
	{
		m.ExcTag = uint32(v571)
		m.ExcVals[0] = uint64(v572)
		m.ExcPending = 1
	}
	goto L5
}
func F__ZL25innobase_create_index_defPK5TABLEPK6st_keymbbP11index_def_tP16mem_block_info_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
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
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v90 int32
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v101 int32
	_ = v101
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v180 int32
	_ = v180
	var v181 int32
	_ = v181
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v207 int32
	_ = v207
	var v217 int32
	_ = v217
	var v218 int32
	_ = v218
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v226 int32
	_ = v226
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v235 int32
	_ = v235
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v249 int32
	_ = v249
	var v255 int32
	_ = v255
	var v267 int32
	_ = v267
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v282 int32
	_ = v282
	var v291 int32
	_ = v291
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v320 int32
	_ = v320
	var v325 int32
	_ = v325
	var v337 int32
	_ = v337
	var v339 int32
	_ = v339
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v350 int32
	_ = v350
	var v351 int32
	_ = v351
	var v352 int32
	_ = v352
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v392 int32
	_ = v392
	var v397 int32
	_ = v397
	var v400 int32
	_ = v400
	var v401 int32
	_ = v401
	var v404 int32
	_ = v404
	var v409 int32
	_ = v409
	var v413 int32
	_ = v413
	var v423 int32
	_ = v423
	var v425 int32
	_ = v425
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v441 int32
	_ = v441
	var v454 int32
	_ = v454
	var v463 int32
	_ = v463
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
	var v473 int32
	_ = v473
	var v475 int32
	_ = v475
	var v477 int32
	_ = v477
	var v480 int32
	_ = v480
	var v483 int32
	_ = v483
	var v485 int32
	_ = v485
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v495 int32
	_ = v495
	var v496 int32
	_ = v496
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v501 int32
	_ = v501
	var v502 int32
	_ = v502
	var v505 int32
	_ = v505
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v514 int32
	_ = v514
	var v515 int32
	_ = v515
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v522 int32
	_ = v522
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v529 int32
	_ = v529
	var v534 int32
	_ = v534
	v4 = l3
	v18 = m.G0
	v20 = v18 - int32(16)
	m.G0 = v20
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(24))), 0, 4)))
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+int32(36))), 0, 4)))
	v31 = l1 + l2*int32(120)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	v34 = v32 * int32(12)
	v38 = (v34 + int32(4)) & int32(-8)
	v39 = v28 + v38
	if base.Ui32(v25) < base.Ui32(v39) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v61 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v61
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4))) = v60
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16, 4))) = v32
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 12, 4))) = l2
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4)))
	v68 = F_strlen(m, v67)
	mBase = m.M
	v70 = v68 + int32(1)
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 8, 4)))
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(24))), 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(36))), 0, 4)))
	v81 = v68&int32(-8) + int32(8)
	v82 = v77 + v81
	if base.Ui32(v74) < base.Ui32(v82) {
		goto L9
	} else {
		goto L10
	}
L2:
	;
	v42 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l6, v34)
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	v50 = v39
	v51 = v22
	v52 = v28
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51+int32(36))), 0, 4))) = v50
	v60 = v51 + v52
	goto L1
L5:
	;
	return
L6:
	;
	if v42 == int32(0) {
		v60 = int32(0)
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42+int32(36))), 0, 4)))
	v50 = v48 + v38
	v51 = v42
	v52 = v48
	goto L4
L8:
	;
	if v70 != 0 {
		goto L14
	} else {
		goto L15
	}
L9:
	;
	v84 = F__Z18mem_heap_add_blockP16mem_block_info_tm(m, l6, v70)
	mBase = m.M
	v85 = m.ExcPending
	if v85 != 0 {
		goto L5
	} else {
		goto L12
	}
L10:
	;
	v92 = v77
	v93 = v71
	v94 = v82
	goto L11
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93+int32(36))), 0, 4))) = v94
	v101 = v92 + v93
	goto L8
L12:
	;
	if v84 == int32(0) {
		v101 = v61
		goto L8
	} else {
		goto L13
	}
L13:
	;
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84+int32(36))), 0, 4)))
	v92 = v90
	v93 = v84
	v94 = v90 + v81
	goto L11
L14:
	;
	base.MemoryCopy(m, v101, v67, v70)
	goto L16
L15:
	;
	goto L16
L16:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 4, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 0, 4))) = v101
	if l4 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v320 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 4)))
	if v320 == int32(2) {
		goto L58
	} else {
		goto L59
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(3)
	goto L17
L19:
	;
	goto L20
L20:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 64, 4)))
	switch v108 - int32(2) {
	case 0:
		goto L25
	default:
		goto L24
	case 2:
		goto L26
	}
L21:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 0, 4))) = v187 - v282
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v295 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 4, 4))) = v295
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v297)), 8, 1))) = uint8(v295)
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 9, 1))) = uint8(v295)
	goto L17
L22:
	;
	v267 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190+v249<<(uint(int32(2))%32))), 0, 4)))
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v267)), 124, 4)))
	if v268 != 0 {
		goto L55
	} else {
		goto L56
	}
L23:
	;
	if v187&int32(1) == int32(0) {
		v282 = v235
		goto L21
	} else {
		goto L54
	}
L24:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v239 << (uint(int32(1)) % 32) & int32(2)
	goto L17
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(64)
	v185 = int32(0)
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
	v187 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v186)), 22, 2))))
	if v187 == v185 {
		v282 = v185
		goto L21
	} else {
		goto L43
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = int32(32)
	v113 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 1, 1))))
	if v113&int32(64) == int32(0) {
		goto L17
	} else {
		goto L27
	}
L27:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 644, 4)))
	if v119 == int32(0) {
		goto L17
	} else {
		goto L28
	}
L28:
	;
	v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 4)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 56, 4)))
	v132 = v119
	v133 = v122 + int32(68)
	goto L29
L29:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133-int32(12))), 0, 4)))
	v148 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
	v149 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 1))))
	if v149 == int32(0) {
		v172 = v148
		v173 = v149
		goto L32
	} else {
		goto L33
	}
L30:
	;
	v179 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 4)))
	v180 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 8, 4)))
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 24, 4))) = v181
	goto L17
L31:
	;
	if v173-v172 != 0 {
		goto L39
	} else {
		goto L40
	}
L32:
	;
	goto L31
L33:
	;
	if v148 != v149 {
		v172 = v148
		v173 = v149
		goto L32
	} else {
		goto L34
	}
L34:
	;
	v153 = int32(1)
	v157 = v145 + v153
	v158 = v125 + v153
	goto L35
L35:
	;
	v161 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 0, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v157)), 0, 1))))
	if v162 == int32(0) {
		v172 = v161
		v173 = v162
		goto L32
	} else {
		goto L37
	}
L36:
	;
	v172 = v161
	v173 = v162
	goto L32
L37:
	;
	v165 = int32(1)
	if v161 == v162 {
		v157 = v157 + v165
		v158 = v158 + v165
		goto L35
	} else {
		goto L38
	}
L38:
	;
	goto L36
L39:
	;
	v178 = v132 - int32(1)
	if v178 != 0 {
		v132 = v178
		v133 = v133 + int32(120)
		goto L29
	} else {
		goto L42
	}
L40:
	;
	goto L41
L41:
	;
	goto L30
L42:
	;
	goto L17
L43:
	;
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v191 = int32(0)
	if v187 == int32(1) {
		v249 = v191
		v255 = v185
		goto L22
	} else {
		goto L44
	}
L44:
	;
	v201 = v191
	v206 = v190
	v207 = v185
	goto L45
L45:
	;
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 0, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v217)), 124, 4)))
	if v218 != 0 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	goto L23
L47:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4)))
	v222 = base.B2i32(v219 != int32(1))
	goto L49
L48:
	;
	v222 = int32(0)
	goto L49
L49:
	;
	v226 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+int32(4))), 0, 4)))
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226)), 124, 4)))
	if v227 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v227)), 4, 4)))
	v232 = base.B2i32(v228 != int32(1))
	goto L52
L51:
	;
	v232 = int32(0)
	goto L52
L52:
	;
	v235 = v222 + v207 + v232
	v237 = v201 + int32(2)
	if v237 != v187&int32(65534) {
		v201 = v237
		v206 = v206 + int32(8)
		v207 = v235
		goto L45
	} else {
		goto L53
	}
L53:
	;
	goto L46
L54:
	;
	v249 = v237
	v255 = v235
	goto L22
L55:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 4, 4)))
	v272 = base.B2i32(v269 != int32(1))
	goto L57
L56:
	;
	v272 = v191
	goto L57
L57:
	;
	v282 = v272 + v255
	goto L21
L58:
	;
	m.G0 = v20 + int32(16)
	return
L59:
	;
	if v32 == int32(0) {
		goto L58
	} else {
		goto L60
	}
L60:
	;
	v325 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v337 = int32(0)
	v339 = v325
	goto L61
L61:
	;
	v344 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 72, 4)))
	v347 = v344 + v337*int32(28)
	if v4 == int32(0) {
		goto L64
	} else {
		goto L65
	}
L62:
	;
	goto L58
L63:
	;
	v358 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v357)), 0, 4)))
	if v356 == int32(0) {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	v350 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 22, 2))))
	v356 = v350
	v357 = v347
	goto L63
L65:
	;
	goto L66
L66:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v352 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 22, 2))))
	v356 = v352
	v357 = v351 + v352<<(uint(int32(2))%32)
	goto L63
L67:
	;
	v463 = int32(12)
	v464 = v337 * v463
	v465 = v339 + v464
	v468 = F__Z33get_innobase_type_from_mysql_typePjPK5Field(m, v20+v463, v358)
	mBase = m.M
	v469 = m.ExcPending
	if v469 != 0 {
		goto L5
	} else {
		goto L86
	}
L68:
	;
	v454 = int32(0)
	goto L67
L69:
	;
	goto L70
L70:
	;
	v362 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 116, 4)))
	v363 = int32(0)
	if v356 != int32(1) {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	v377 = v363
	v378 = v362
	v379 = v363
	goto L74
L72:
	;
	v423 = v363
	v425 = v363
	goto L73
L73:
	;
	v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v362+v423<<(uint(int32(2))%32))), 0, 4)))
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v437)), 124, 4)))
	if v438 == int32(0) {
		v454 = v425
		goto L67
	} else {
		goto L84
	}
L74:
	;
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v388)), 124, 4)))
	if v389 == int32(0) {
		v397 = v379
		goto L76
	} else {
		goto L77
	}
L75:
	;
	if v356&int32(1) == int32(0) {
		v454 = v409
		goto L67
	} else {
		goto L83
	}
L76:
	;
	v400 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v378+int32(4))), 0, 4)))
	v401 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v400)), 124, 4)))
	if v401 == int32(0) {
		v409 = v397
		goto L79
	} else {
		goto L80
	}
L77:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 4, 4)))
	if v392 == int32(1) {
		v397 = v379
		goto L76
	} else {
		goto L78
	}
L78:
	;
	v397 = v379 + int32(1)
	goto L76
L79:
	;
	v413 = v377 + int32(2)
	if v356&int32(65534) != v413 {
		v377 = v413
		v378 = v378 + int32(8)
		v379 = v409
		goto L74
	} else {
		goto L82
	}
L80:
	;
	v404 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v401)), 4, 4)))
	if v404 == int32(1) {
		v409 = v397
		goto L79
	} else {
		goto L81
	}
L81:
	;
	v409 = v397 + int32(1)
	goto L79
L82:
	;
	goto L75
L83:
	;
	v423 = v413
	v425 = v409
	goto L73
L84:
	;
	v441 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v438)), 4, 4)))
	if v441 == int32(1) {
		v454 = v425
		goto L67
	} else {
		goto L85
	}
L85:
	;
	v454 = v425 + int32(1)
	goto L67
L86:
	;
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 124, 4)))
	if v470 == int32(0) {
		goto L89
	} else {
		goto L90
	}
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 0, 4))) = v483
	v485 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 24, 2))))
	v489 = int32(base.Ui32(v485&int32(128)) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 9, 1))) = uint8(v489)
	switch v468 - int32(5) {
	case 0, 9:
		goto L94
	default:
		goto L95
	}
L88:
	;
	v480 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 22, 2))))
	v483 = v480 - v454
	goto L87
L89:
	;
	v473 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 8, 1))) = uint8(v473)
	goto L88
L90:
	;
	goto L91
L91:
	;
	v475 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v470)), 4, 4)))
	v477 = base.B2i32(v475 != int32(1))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 8, 1))) = uint8(v477)
	if v475 != int32(1) {
		v483 = v454
		goto L87
	} else {
		goto L92
	}
L92:
	;
	goto L88
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v465)), 4, 4))) = v522
	v524 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 20, 4)))
	v526 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524+v464)), 8, 1))))
	if v526 == int32(1) {
		goto L106
	} else {
		goto L107
	}
L94:
	;
	v521 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 12, 4)))
	v522 = v521
	goto L93
L95:
	;
	v493 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 12, 4)))
	v494 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v495 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v494)), 152, 4)))
	v496 = m.T0[v495].(func(*base.Module, int32) int32)(m, v358)
	mBase = m.M
	v497 = m.ExcPending
	if v497 != 0 {
		goto L5
	} else {
		goto L96
	}
L96:
	;
	if base.Ui32(v493) < base.Ui32(v496) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v499 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v500 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v499)), 240, 4)))
	v501 = m.T0[v500].(func(*base.Module, int32) int32)(m, v358)
	mBase = m.M
	v502 = m.ExcPending
	if v502 != 0 {
		goto L5
	} else {
		goto L100
	}
L98:
	;
	goto L99
L99:
	;
	v505 = int32(0)
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 240, 4)))
	v508 = m.T0[v507].(func(*base.Module, int32) int32)(m, v358)
	mBase = m.M
	v509 = m.ExcPending
	if v509 != 0 {
		goto L5
	} else {
		goto L102
	}
L100:
	;
	if v501 != int32(15) {
		goto L94
	} else {
		goto L101
	}
L101:
	;
	goto L99
L102:
	;
	if v508 != int32(15) {
		v522 = v505
		goto L93
	} else {
		goto L103
	}
L103:
	;
	v512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 12, 4)))
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 0, 4)))
	v514 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v513)), 152, 4)))
	v515 = m.T0[v514].(func(*base.Module, int32) int32)(m, v358)
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L5
	} else {
		goto L104
	}
L104:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v358)), 148, 4)))
	if base.Ui32(v515-v517) <= base.Ui32(v512) {
		v522 = v505
		goto L93
	} else {
		goto L105
	}
L105:
	;
	goto L94
L106:
	;
	v529 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 8, 4))) = v529 | int32(128)
	goto L108
L107:
	;
	goto L108
L108:
	;
	v534 = v337 + int32(1)
	if v534 != v32 {
		v337 = v534
		v339 = v524
		goto L61
	} else {
		goto L109
	}
L109:
	;
	goto L62
}
func F__ZL25innodb_binlog_write_cacheP11st_io_cachePK8rpl_gtidP31handler_binlog_event_group_infoP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68, v68__h uint64
	_, _ = v68, v68__h
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v137 int64
	_ = v137
	var v139 int64
	_ = v139
	var v142 int64
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v187 int64
	_ = v187
	var v197 int32
	_ = v197
	var v198 int64
	_ = v198
	var v199 int64
	_ = v199
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v204 int64
	_ = v204
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v240 int32
	_ = v240
	var v242 int64
	_ = v242
	var v250 int32
	_ = v250
	var v251 int64
	_ = v251
	var v252 int64
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v257 int64
	_ = v257
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v281 int32
	_ = v281
	var v284 int32
	_ = v284
	var v293 int32
	_ = v293
	var v295 int64
	_ = v295
	var v303 int32
	_ = v303
	var v304 int64
	_ = v304
	var v305 int64
	_ = v305
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int64
	_ = v310
	var v320 int32
	_ = v320
	var v322 int32
	_ = v322
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v346 int32
	_ = v346
	var v348 int64
	_ = v348
	var v356 int32
	_ = v356
	var v357 int64
	_ = v357
	var v358 int64
	_ = v358
	var v360 int32
	_ = v360
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int64
	_ = v363
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v399 int32
	_ = v399
	var v401 int64
	_ = v401
	var v409 int32
	_ = v409
	var v410 int64
	_ = v410
	var v411 int64
	_ = v411
	var v413 int32
	_ = v413
	var v414 int32
	_ = v414
	var v415 int32
	_ = v415
	var v416 int64
	_ = v416
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v440 int32
	_ = v440
	var v443 int32
	_ = v443
	var v452 int32
	_ = v452
	var v454 int32
	_ = v454
	var v455 int64
	_ = v455
	var v463 int32
	_ = v463
	var v464 int64
	_ = v464
	var v465 int64
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v469 int32
	_ = v469
	var v470 int64
	_ = v470
	var v480 int32
	_ = v480
	var v482 int32
	_ = v482
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v510 int32
	_ = v510
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v518 int32
	_ = v518
	var v522 int32
	_ = v522
	var v527 int32
	_ = v527
	var v530 int64
	_ = v530
	var v531 int64
	_ = v531
	var v532 int64
	_ = v532
	var v540 int32
	_ = v540
	var v541 int64
	_ = v541
	var v542 int64
	_ = v542
	var v544 int32
	_ = v544
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v547 int64
	_ = v547
	var v557 int32
	_ = v557
	var v559 int32
	_ = v559
	var v571 int32
	_ = v571
	var v574 int32
	_ = v574
	var v583 int32
	_ = v583
	var v584 int64
	_ = v584
	var v592 int32
	_ = v592
	var v593 int64
	_ = v593
	var v594 int64
	_ = v594
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v598 int32
	_ = v598
	var v599 int64
	_ = v599
	var v609 int32
	_ = v609
	var v611 int32
	_ = v611
	var v623 int32
	_ = v623
	var v626 int32
	_ = v626
	var v635 int32
	_ = v635
	var v636 int64
	_ = v636
	var v644 int32
	_ = v644
	var v645 int64
	_ = v645
	var v646 int64
	_ = v646
	var v648 int32
	_ = v648
	var v649 int32
	_ = v649
	var v650 int32
	_ = v650
	var v651 int64
	_ = v651
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v675 int32
	_ = v675
	var v678 int32
	_ = v678
	var v687 int32
	_ = v687
	var v690 int64
	_ = v690
	var v698 int32
	_ = v698
	var v699 int64
	_ = v699
	var v700 int64
	_ = v700
	var v702 int32
	_ = v702
	var v703 int32
	_ = v703
	var v704 int32
	_ = v704
	var v705 int64
	_ = v705
	var v715 int32
	_ = v715
	var v717 int32
	_ = v717
	var v729 int32
	_ = v729
	var v732 int32
	_ = v732
	var v741 int32
	_ = v741
	var v744 int64
	_ = v744
	var v752 int32
	_ = v752
	var v753 int64
	_ = v753
	var v754 int64
	_ = v754
	var v756 int32
	_ = v756
	var v757 int32
	_ = v757
	var v758 int32
	_ = v758
	var v759 int64
	_ = v759
	var v769 int32
	_ = v769
	var v771 int32
	_ = v771
	var v783 int32
	_ = v783
	var v786 int32
	_ = v786
	var v796 int32
	_ = v796
	var v797 int32
	_ = v797
	var v798 int32
	_ = v798
	var v802 int32
	_ = v802
	var v805 int64
	_ = v805
	var v806 int64
	_ = v806
	var v807 int64
	_ = v807
	var v815 int32
	_ = v815
	var v816 int64
	_ = v816
	var v817 int64
	_ = v817
	var v819 int32
	_ = v819
	var v820 int32
	_ = v820
	var v821 int32
	_ = v821
	var v822 int64
	_ = v822
	var v832 int32
	_ = v832
	var v834 int32
	_ = v834
	var v846 int32
	_ = v846
	var v849 int32
	_ = v849
	var v858 int32
	_ = v858
	var v859 int64
	_ = v859
	var v867 int32
	_ = v867
	var v868 int64
	_ = v868
	var v869 int64
	_ = v869
	var v871 int32
	_ = v871
	var v872 int32
	_ = v872
	var v873 int32
	_ = v873
	var v874 int64
	_ = v874
	var v884 int32
	_ = v884
	var v886 int32
	_ = v886
	var v898 int32
	_ = v898
	var v901 int32
	_ = v901
	var v910 int32
	_ = v910
	var v911 int64
	_ = v911
	var v919 int32
	_ = v919
	var v920 int64
	_ = v920
	var v921 int64
	_ = v921
	var v923 int32
	_ = v923
	var v924 int32
	_ = v924
	var v925 int32
	_ = v925
	var v926 int64
	_ = v926
	var v936 int32
	_ = v936
	var v938 int32
	_ = v938
	var v950 int32
	_ = v950
	var v953 int32
	_ = v953
	var v962 int32
	_ = v962
	var v965 int64
	_ = v965
	var v973 int32
	_ = v973
	var v974 int64
	_ = v974
	var v975 int64
	_ = v975
	var v977 int32
	_ = v977
	var v978 int32
	_ = v978
	var v979 int32
	_ = v979
	var v980 int64
	_ = v980
	var v990 int32
	_ = v990
	var v992 int32
	_ = v992
	var v1004 int32
	_ = v1004
	var v1007 int32
	_ = v1007
	var v1016 int32
	_ = v1016
	var v1019 int64
	_ = v1019
	var v1027 int32
	_ = v1027
	var v1028 int64
	_ = v1028
	var v1029 int64
	_ = v1029
	var v1031 int32
	_ = v1031
	var v1032 int32
	_ = v1032
	var v1033 int32
	_ = v1033
	var v1034 int64
	_ = v1034
	var v1044 int32
	_ = v1044
	var v1046 int32
	_ = v1046
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1070 int32
	_ = v1070
	var v1072 int32
	_ = v1072
	var v1073 int64
	_ = v1073
	var v1081 int32
	_ = v1081
	var v1082 int64
	_ = v1082
	var v1083 int64
	_ = v1083
	var v1085 int32
	_ = v1085
	var v1086 int32
	_ = v1086
	var v1087 int32
	_ = v1087
	var v1088 int64
	_ = v1088
	var v1098 int32
	_ = v1098
	var v1100 int32
	_ = v1100
	var v1112 int32
	_ = v1112
	var v1115 int32
	_ = v1115
	var v1125 int64
	_ = v1125
	var v1133 int32
	_ = v1133
	var v1134 int64
	_ = v1134
	var v1135 int64
	_ = v1135
	var v1137 int32
	_ = v1137
	var v1138 int32
	_ = v1138
	var v1139 int32
	_ = v1139
	var v1140 int64
	_ = v1140
	var v1150 int32
	_ = v1150
	var v1152 int32
	_ = v1152
	var v1164 int32
	_ = v1164
	var v1167 int32
	_ = v1167
	var v1181 int32
	_ = v1181
	var v1183 int32
	_ = v1183
	var v1192 int32
	_ = v1192
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int64
	_ = v1199
	var v1200 int32
	_ = v1200
	var v1205 int32
	_ = v1205
	var v1206 int64
	_ = v1206
	var v1209 int64
	_ = v1209
	var v1210 int64
	_ = v1210
	var v1211 int64
	_ = v1211
	var v1212 int32
	_ = v1212
	var v1213 int32
	_ = v1213
	var v1216 int64
	_ = v1216
	var v1217 int32
	_ = v1217
	var v1218 int64
	_ = v1218
	var v1223 int32
	_ = v1223
	var v1224 int32
	_ = v1224
	var v1227 int32
	_ = v1227
	var v1232 int32
	_ = v1232
	var v1234 int64
	_ = v1234
	var v1236 int32
	_ = v1236
	var v1237 int32
	_ = v1237
	var v1245 int32
	_ = v1245
	var v1250 int32
	_ = v1250
	var v1252 int32
	_ = v1252
	var v1254 int32
	_ = v1254
	var v1255 int32
	_ = v1255
	var v1258 int32
	_ = v1258
	var v1261 int64
	_ = v1261
	var v1262 int32
	_ = v1262
	var v1264 int64
	_ = v1264
	var v1265 int32
	_ = v1265
	var v1266 int32
	_ = v1266
	var v1267 int32
	_ = v1267
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1275 int64
	_ = v1275
	var v1276 int32
	_ = v1276
	var v1278 int64
	_ = v1278
	var v1279 int32
	_ = v1279
	var v1280 int32
	_ = v1280
	var v1281 int32
	_ = v1281
	var v1282 int32
	_ = v1282
	var v1287 int64
	_ = v1287
	var v1290 int32
	_ = v1290
	var v1295 int64
	_ = v1295
	v17 = m.G0
	v19 = v17 - int32(176)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	if v21 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v25 = F___wrap_malloc(m, int32(392))
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L6
	} else {
		goto L7
	}
L2:
	;
	v73 = v21
	goto L3
L3:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v74 != 0 {
		goto L20
	} else {
		goto L21
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 60, 4))) = int32(10)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 8))) = int64(-1)
	v66 = int32(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 64, 2))) = uint16(v66)
	v68, v68__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v25, int32(44), v68, v68__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = v25
	v73 = v25
	goto L3
L5:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = int32(0)
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8707404), int32(8704395), int32(2831))
	mBase = m.M
	v61 = m.ExcPending
	if v61 != 0 {
		goto L6
	} else {
		goto L19
	}
L6:
	;
	return
L7:
	;
	if v25 != 0 {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v28 = F_lf_pinbox_get_pins(m, int32(27587452))
	mBase = m.M
	v29 = m.ExcPending
	if v29 != 0 {
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(392)
	F_my_error(m, int32(1037), int32(0), v19)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L6
	} else {
		goto L18
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 40, 4))) = v28
	if v28 != 0 {
		goto L4
	} else {
		goto L12
	}
L12:
	;
	v32 = int32(0)
	F_my_error(m, int32(1041), v32, v32)
	mBase = m.M
	v35 = m.ExcPending
	if v35 != 0 {
		goto L6
	} else {
		goto L13
	}
L13:
	;
	if v25 == int32(0) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	goto L5
L15:
	;
	F_dlfree(m, v25)
	mBase = m.M
	goto L14
L16:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v39 == int32(0) {
		goto L15
	} else {
		goto L17
	}
L17:
	;
	v43 = F_malloc_usable_size(m, v25)
	mBase = m.M
	v46 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v43))
	goto L15
L18:
	;
	goto L5
L19:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L20:
	;
	v78 = v19 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 4))) = int32(16873924)
	v81 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 8, 4))) = v81
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v81)
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 13, 4))) = v85
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	if base.Ui32(v87) < base.Ui32(int32(65)) {
		goto L25
	} else {
		goto L26
	}
L21:
	;
	goto L22
L22:
	;
	v127 = m.G0
	v128 = int32(16)
	v129 = v127 - v128
	m.G0 = v129
	v132 = v19 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 8, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 0, 4))) = int32(16873772)
	v137 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 16, 8))) = v137
	v139 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 36, 4))) = int32(0)
	v142 = v139 - v137
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 24, 4))) = uint32(v142)
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	if v147 == int32(2) {
		goto L36
	} else {
		goto L37
	}
L23:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4)))
	F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v19+int32(8), v78, l3, int32(6), v120)
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L6
	} else {
		goto L34
	}
L24:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812944), int32(8704395), int32(635))
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L6
	} else {
		goto L33
	}
L25:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 17, 1))) = uint8(v87)
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	if base.Ui32(int32(65)) <= base.Ui32(v91) {
		goto L24
	} else {
		goto L28
	}
L26:
	;
	goto L27
L27:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812994), int32(8704395), int32(633))
	mBase = m.M
	v113 = m.ExcPending
	if v113 != 0 {
		goto L6
	} else {
		goto L32
	}
L28:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 18, 1))) = uint8(v91)
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v97 = v95 + v96
	if v97 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, v19+int32(43), v74+int32(12), v97)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 4, 4)))
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 4, 4))) = v103 + v104 + int32(7)
	goto L23
L32:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L33:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L34:
	;
	goto L22
L35:
	;
	v1252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 40, 4)))
	F__Z20fsp_binlog_write_recP15chunk_data_baseP5mtr_thP7LF_PINS(m, v19+int32(8), v132, l3, int32(1), v1252)
	mBase = m.M
	v1254 = m.ExcPending
	if v1254 != 0 {
		goto L6
	} else {
		goto L156
	}
L36:
	;
	v150 = int32(40)
	goto L38
L37:
	;
	v150 = v128
	goto L38
L38:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v150)), 0, 4)))
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 28, 4))) = v144 + v152 - (v154 + v155)
	v159 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4))) = v159
	v162 = v19 + int32(64)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v162
	if v159 == int32(0) {
		v1183 = v162
		goto L39
	} else {
		goto L40
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 32, 4))) = v1183 - v162
	v1192 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 1))))
	if v1192 == int32(1) {
		goto L142
	} else {
		goto L143
	}
L40:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	if v166 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 56, 4)))
	if v517 != 0 {
		goto L80
	} else {
		goto L81
	}
L42:
	;
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 1))))
	if v169 != 0 {
		goto L41
	} else {
		goto L43
	}
L43:
	;
	v171 = v129 + int32(12)
	v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 8, 4)))
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 4, 4)))
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612428, 0, 4)))
	v177 = v175 - int32(-64)
	v178 = F___pthread_mutex_lock(m, v177)
	mBase = m.M
	v184 = F_my_hash_search(m, v175, v166+int32(4), v172+v173+int32(8))
	mBase = m.M
	v185 = m.ExcPending
	if v185 != 0 {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	if v184 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4)))
	v187 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 152, 8)))
	if v187 != int64(0) {
		goto L48
	} else {
		goto L49
	}
L46:
	;
	goto L47
L47:
	;
	v510 = F___pthread_mutex_unlock(m, v177)
	mBase = m.M
	if v184 != 0 {
		goto L75
	} else {
		goto L76
	}
L48:
	;
	v197 = v186 & int32(-8)
	v198 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 8)))
	v199 = int64(-1)
	v201 = v186 & int32(7)
	v202 = int32(3)
	v203 = v201 << (uint(v202) % 32)
	v204 = base.I64_extend_i32_u(v203)
	v214 = int32(66) - base.I32_wrap_i64(base.I64_clz(v187|int64(1)))
	v216 = int32(base.Ui32(v214) >> (uint(v202) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 0, 8))) = v198&(v199<<(uint(v204)%64)^v199) | (base.I64_extend_i32_u(v216-int32(base.Ui32(v214)>>(uint(int32(6))%32)))|v187<<(uint(int64(3))%64))<<(uint(v204)%64)
	v228 = v216 + int32(1)
	v231 = int32(base.Ui32(v228)>>(uint(v202)%32)) | v228
	if base.Ui32(int32(8)) <= base.Ui32(v231+v201) {
		goto L52
	} else {
		goto L53
	}
L49:
	;
	v454 = v186
	goto L50
L50:
	;
	v455 = int64(0)
	v463 = v454 & int32(-8)
	v464 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 8)))
	v465 = int64(-1)
	v467 = v454 & int32(7)
	v468 = int32(3)
	v469 = v467 << (uint(v468) % 32)
	v470 = base.I64_extend_i32_u(v469)
	v480 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v482 = int32(base.Ui32(v480) >> (uint(v468) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 8))) = v464&(v465<<(uint(v470)%64)^v465) | (base.I64_extend_i32_u(v482-int32(base.Ui32(v480)>>(uint(int32(6))%32)))|v455)<<(uint(v470)%64)
	v494 = v482 + int32(1)
	v497 = int32(base.Ui32(v494)>>(uint(v468)%32)) | v494
	if base.Ui32(int32(8)) <= base.Ui32(v497+v467) {
		goto L72
	} else {
		goto L73
	}
L51:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v240
	v242 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 160, 8)))
	v250 = v240 & int32(-8)
	v251 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 8)))
	v252 = int64(-1)
	v254 = v240 & int32(7)
	v255 = int32(3)
	v256 = v254 << (uint(v255) % 32)
	v257 = base.I64_extend_i32_u(v256)
	v267 = int32(66) - base.I32_wrap_i64(base.I64_clz(v242|int64(1)))
	v269 = int32(base.Ui32(v267) >> (uint(v255) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 0, 8))) = v251&(v252<<(uint(v257)%64)^v252) | (base.I64_extend_i32_u(v269-int32(base.Ui32(v267)>>(uint(int32(6))%32)))|v242<<(uint(int64(3))%64))<<(uint(v257)%64)
	v281 = v269 + int32(1)
	v284 = int32(base.Ui32(v281)>>(uint(v255)%32)) | v281
	if base.Ui32(int32(8)) <= base.Ui32(v284+v254) {
		goto L56
	} else {
		goto L57
	}
L52:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 8, 8))) = int64(base.Ui64(v187) >> (uint(base.I64_extend_i32_u(int32(61)-v203)) % 64))
	goto L54
L53:
	;
	goto L54
L54:
	;
	v240 = v186 + v231
	goto L51
L55:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v293
	v295 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 168, 8)))
	v303 = v293 & int32(-8)
	v304 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 8)))
	v305 = int64(-1)
	v307 = v293 & int32(7)
	v308 = int32(3)
	v309 = v307 << (uint(v308) % 32)
	v310 = base.I64_extend_i32_u(v309)
	v320 = int32(66) - base.I32_wrap_i64(base.I64_clz(v295|int64(1)))
	v322 = int32(base.Ui32(v320) >> (uint(v308) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 8))) = v304&(v305<<(uint(v310)%64)^v305) | (base.I64_extend_i32_u(v322-int32(base.Ui32(v320)>>(uint(int32(6))%32)))|v295<<(uint(int64(3))%64))<<(uint(v310)%64)
	v334 = v322 + int32(1)
	v337 = int32(base.Ui32(v334)>>(uint(v308)%32)) | v334
	if base.Ui32(int32(8)) <= base.Ui32(v337+v307) {
		goto L60
	} else {
		goto L61
	}
L56:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v250)), 8, 8))) = int64(base.Ui64(v242) >> (uint(base.I64_extend_i32_u(int32(61)-v256)) % 64))
	goto L58
L57:
	;
	goto L58
L58:
	;
	v293 = v240 + v284
	goto L55
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v346
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 176, 8)))
	v356 = v346 & int32(-8)
	v357 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 8)))
	v358 = int64(-1)
	v360 = v346 & int32(7)
	v361 = int32(3)
	v362 = v360 << (uint(v361) % 32)
	v363 = base.I64_extend_i32_u(v362)
	v373 = int32(66) - base.I32_wrap_i64(base.I64_clz(v348|int64(1)))
	v375 = int32(base.Ui32(v373) >> (uint(v361) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 0, 8))) = v357&(v358<<(uint(v363)%64)^v358) | (base.I64_extend_i32_u(v375-int32(base.Ui32(v373)>>(uint(int32(6))%32)))|v348<<(uint(int64(3))%64))<<(uint(v363)%64)
	v387 = v375 + int32(1)
	v390 = int32(base.Ui32(v387)>>(uint(v361)%32)) | v387
	if base.Ui32(int32(8)) <= base.Ui32(v390+v360) {
		goto L64
	} else {
		goto L65
	}
L60:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 8, 8))) = int64(base.Ui64(v295) >> (uint(base.I64_extend_i32_u(int32(61)-v309)) % 64))
	goto L62
L61:
	;
	goto L62
L62:
	;
	v346 = v293 + v337
	goto L59
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v399
	v401 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v184)), 184, 8)))
	v409 = v399 & int32(-8)
	v410 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 8)))
	v411 = int64(-1)
	v413 = v399 & int32(7)
	v414 = int32(3)
	v415 = v413 << (uint(v414) % 32)
	v416 = base.I64_extend_i32_u(v415)
	v426 = int32(66) - base.I32_wrap_i64(base.I64_clz(v401|int64(1)))
	v428 = int32(base.Ui32(v426) >> (uint(v414) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 0, 8))) = v410&(v411<<(uint(v416)%64)^v411) | (base.I64_extend_i32_u(v428-int32(base.Ui32(v426)>>(uint(int32(6))%32)))|v401<<(uint(int64(3))%64))<<(uint(v416)%64)
	v440 = v428 + int32(1)
	v443 = int32(base.Ui32(v440)>>(uint(v414)%32)) | v440
	if base.Ui32(int32(8)) <= base.Ui32(v443+v413) {
		goto L68
	} else {
		goto L69
	}
L64:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v356)), 8, 8))) = int64(base.Ui64(v348) >> (uint(base.I64_extend_i32_u(int32(61)-v362)) % 64))
	goto L66
L65:
	;
	goto L66
L66:
	;
	v399 = v346 + v390
	goto L63
L67:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v452
	v454 = v452
	goto L50
L68:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v409)), 8, 8))) = int64(base.Ui64(v401) >> (uint(base.I64_extend_i32_u(int32(61)-v415)) % 64))
	goto L70
L69:
	;
	goto L70
L70:
	;
	v452 = v399 + v443
	goto L67
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v171)), 0, 4))) = v454 + v497
	goto L47
L72:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 8, 8))) = int64(base.Ui64(v455) >> (uint(base.I64_extend_i32_u(int32(61)-v469)) % 64))
	goto L74
L73:
	;
	goto L74
L74:
	;
	goto L71
L75:
	;
	v511 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4)))
	v1183 = v511
	goto L39
L76:
	;
	goto L77
L77:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8519471), int32(8704395), int32(378))
	mBase = m.M
	v516 = m.ExcPending
	if v516 != 0 {
		goto L6
	} else {
		goto L78
	}
L78:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v1181
	v1183 = v1181
	goto L39
L80:
	;
	v518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 52, 4))) = v518
	if v518 == int32(0) {
		goto L84
	} else {
		goto L85
	}
L81:
	;
	goto L82
L82:
	;
	v1125 = int64(0)
	v1133 = v162 & int32(-8)
	v1134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 8)))
	v1135 = int64(-1)
	v1137 = v162 & int32(7)
	v1138 = int32(3)
	v1139 = v1137 << (uint(v1138) % 32)
	v1140 = base.I64_extend_i32_u(v1139)
	v1150 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v1152 = int32(base.Ui32(v1150) >> (uint(v1138) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 0, 8))) = v1134&(v1135<<(uint(v1140)%64)^v1135) | (base.I64_extend_i32_u(v1152-int32(base.Ui32(v1150)>>(uint(int32(6))%32)))|v1125)<<(uint(v1140)%64)
	v1164 = v1152 + int32(1)
	v1167 = int32(base.Ui32(v1164)>>(uint(v1138)%32)) | v1164
	if base.Ui32(int32(8)) <= base.Ui32(v1167+v1137) {
		goto L137
	} else {
		goto L138
	}
L83:
	;
	v802 = v159 + v797<<(uint(int32(5))%32)
	v805 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(56))), 0, 8)))
	v806 = int64(1)
	v807 = v805 + v806
	v815 = v798 & int32(-8)
	v816 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 8)))
	v817 = int64(-1)
	v819 = v798 & int32(7)
	v820 = int32(3)
	v821 = v819 << (uint(v820) % 32)
	v822 = base.I64_extend_i32_u(v821)
	v832 = int32(66) - base.I32_wrap_i64(base.I64_clz(v807|v806))
	v834 = int32(base.Ui32(v832) >> (uint(v820) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 0, 8))) = v816&(v817<<(uint(v822)%64)^v817) | (base.I64_extend_i32_u(v834-int32(base.Ui32(v832)>>(uint(int32(6))%32)))|v807<<(uint(int64(3))%64))<<(uint(v822)%64)
	v846 = v834 + int32(1)
	v849 = int32(base.Ui32(v846)>>(uint(v820)%32)) | v846
	if base.Ui32(int32(8)) <= base.Ui32(v849+v819) {
		goto L109
	} else {
		goto L110
	}
L84:
	;
	v797 = v517
	v798 = v162
	goto L83
L85:
	;
	goto L86
L86:
	;
	v522 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 56, 4)))
	if v522 == int32(0) {
		v797 = v517
		v798 = v162
		goto L83
	} else {
		goto L87
	}
L87:
	;
	v527 = v518 + v522<<(uint(int32(5))%32)
	v530 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527+int32(56))), 0, 8)))
	v531 = int64(1)
	v532 = v530 + v531
	v540 = v162 & int32(-8)
	v541 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 8)))
	v542 = int64(-1)
	v544 = v162 & int32(7)
	v545 = int32(3)
	v546 = v544 << (uint(v545) % 32)
	v547 = base.I64_extend_i32_u(v546)
	v557 = int32(66) - base.I32_wrap_i64(base.I64_clz(v532|v531))
	v559 = int32(base.Ui32(v557) >> (uint(v545) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 0, 8))) = v541&(v542<<(uint(v547)%64)^v542) | (base.I64_extend_i32_u(v559-int32(base.Ui32(v557)>>(uint(int32(6))%32)))|v532<<(uint(int64(3))%64))<<(uint(v547)%64)
	v571 = v559 + int32(1)
	v574 = int32(base.Ui32(v571)>>(uint(v545)%32)) | v571
	if base.Ui32(int32(8)) <= base.Ui32(v574+v544) {
		goto L89
	} else {
		goto L90
	}
L88:
	;
	v584 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 24, 8)))
	v592 = v583 & int32(-8)
	v593 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 8)))
	v594 = int64(-1)
	v596 = v583 & int32(7)
	v597 = int32(3)
	v598 = v596 << (uint(v597) % 32)
	v599 = base.I64_extend_i32_u(v598)
	v609 = int32(66) - base.I32_wrap_i64(base.I64_clz(v584|int64(1)))
	v611 = int32(base.Ui32(v609) >> (uint(v597) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 0, 8))) = v593&(v594<<(uint(v599)%64)^v594) | (base.I64_extend_i32_u(v611-int32(base.Ui32(v609)>>(uint(int32(6))%32)))|v584<<(uint(int64(3))%64))<<(uint(v599)%64)
	v623 = v611 + int32(1)
	v626 = int32(base.Ui32(v623)>>(uint(v597)%32)) | v623
	if base.Ui32(int32(8)) <= base.Ui32(v626+v596) {
		goto L93
	} else {
		goto L94
	}
L89:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v540)), 8, 8))) = int64(base.Ui64(v532) >> (uint(base.I64_extend_i32_u(int32(61)-v546)) % 64))
	goto L91
L90:
	;
	goto L91
L91:
	;
	v583 = v162 + v574
	goto L88
L92:
	;
	v636 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 32, 8)))
	v644 = v635 & int32(-8)
	v645 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 8)))
	v646 = int64(-1)
	v648 = v635 & int32(7)
	v649 = int32(3)
	v650 = v648 << (uint(v649) % 32)
	v651 = base.I64_extend_i32_u(v650)
	v661 = int32(66) - base.I32_wrap_i64(base.I64_clz(v636|int64(1)))
	v663 = int32(base.Ui32(v661) >> (uint(v649) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 0, 8))) = v645&(v646<<(uint(v651)%64)^v646) | (base.I64_extend_i32_u(v663-int32(base.Ui32(v661)>>(uint(int32(6))%32)))|v636<<(uint(int64(3))%64))<<(uint(v651)%64)
	v675 = v663 + int32(1)
	v678 = int32(base.Ui32(v675)>>(uint(v649)%32)) | v675
	if base.Ui32(int32(8)) <= base.Ui32(v678+v648) {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v592)), 8, 8))) = int64(base.Ui64(v584) >> (uint(base.I64_extend_i32_u(int32(61)-v598)) % 64))
	goto L95
L94:
	;
	goto L95
L95:
	;
	v635 = v583 + v626
	goto L92
L96:
	;
	v690 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527+int32(40))), 0, 8)))
	v698 = v687 & int32(-8)
	v699 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 8)))
	v700 = int64(-1)
	v702 = v687 & int32(7)
	v703 = int32(3)
	v704 = v702 << (uint(v703) % 32)
	v705 = base.I64_extend_i32_u(v704)
	v715 = int32(66) - base.I32_wrap_i64(base.I64_clz(v690|int64(1)))
	v717 = int32(base.Ui32(v715) >> (uint(v703) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 0, 8))) = v699&(v700<<(uint(v705)%64)^v700) | (base.I64_extend_i32_u(v717-int32(base.Ui32(v715)>>(uint(int32(6))%32)))|v690<<(uint(int64(3))%64))<<(uint(v705)%64)
	v729 = v717 + int32(1)
	v732 = int32(base.Ui32(v729)>>(uint(v703)%32)) | v729
	if base.Ui32(int32(8)) <= base.Ui32(v732+v702) {
		goto L101
	} else {
		goto L102
	}
L97:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v644)), 8, 8))) = int64(base.Ui64(v636) >> (uint(base.I64_extend_i32_u(int32(61)-v650)) % 64))
	goto L99
L98:
	;
	goto L99
L99:
	;
	v687 = v635 + v678
	goto L96
L100:
	;
	v744 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527+int32(48))), 0, 8)))
	v752 = v741 & int32(-8)
	v753 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 8)))
	v754 = int64(-1)
	v756 = v741 & int32(7)
	v757 = int32(3)
	v758 = v756 << (uint(v757) % 32)
	v759 = base.I64_extend_i32_u(v758)
	v769 = int32(66) - base.I32_wrap_i64(base.I64_clz(v744|int64(1)))
	v771 = int32(base.Ui32(v769) >> (uint(v757) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 0, 8))) = v753&(v754<<(uint(v759)%64)^v754) | (base.I64_extend_i32_u(v771-int32(base.Ui32(v769)>>(uint(int32(6))%32)))|v744<<(uint(int64(3))%64))<<(uint(v759)%64)
	v783 = v771 + int32(1)
	v786 = int32(base.Ui32(v783)>>(uint(v757)%32)) | v783
	if base.Ui32(int32(8)) <= base.Ui32(v786+v756) {
		goto L105
	} else {
		goto L106
	}
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v698)), 8, 8))) = int64(base.Ui64(v690) >> (uint(base.I64_extend_i32_u(int32(61)-v704)) % 64))
	goto L103
L102:
	;
	goto L103
L103:
	;
	v741 = v687 + v732
	goto L100
L104:
	;
	v796 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 56, 4)))
	v797 = v796
	v798 = v741 + v786
	goto L83
L105:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v752)), 8, 8))) = int64(base.Ui64(v744) >> (uint(base.I64_extend_i32_u(int32(61)-v758)) % 64))
	goto L107
L106:
	;
	goto L107
L107:
	;
	goto L104
L108:
	;
	v859 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 8)))
	v867 = v858 & int32(-8)
	v868 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 8)))
	v869 = int64(-1)
	v871 = v858 & int32(7)
	v872 = int32(3)
	v873 = v871 << (uint(v872) % 32)
	v874 = base.I64_extend_i32_u(v873)
	v884 = int32(66) - base.I32_wrap_i64(base.I64_clz(v859|int64(1)))
	v886 = int32(base.Ui32(v884) >> (uint(v872) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 0, 8))) = v868&(v869<<(uint(v874)%64)^v869) | (base.I64_extend_i32_u(v886-int32(base.Ui32(v884)>>(uint(int32(6))%32)))|v859<<(uint(int64(3))%64))<<(uint(v874)%64)
	v898 = v886 + int32(1)
	v901 = int32(base.Ui32(v898)>>(uint(v872)%32)) | v898
	if base.Ui32(int32(8)) <= base.Ui32(v901+v871) {
		goto L113
	} else {
		goto L114
	}
L109:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v815)), 8, 8))) = int64(base.Ui64(v807) >> (uint(base.I64_extend_i32_u(int32(61)-v821)) % 64))
	goto L111
L110:
	;
	goto L111
L111:
	;
	v858 = v798 + v849
	goto L108
L112:
	;
	v911 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 8)))
	v919 = v910 & int32(-8)
	v920 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 0, 8)))
	v921 = int64(-1)
	v923 = v910 & int32(7)
	v924 = int32(3)
	v925 = v923 << (uint(v924) % 32)
	v926 = base.I64_extend_i32_u(v925)
	v936 = int32(66) - base.I32_wrap_i64(base.I64_clz(v911|int64(1)))
	v938 = int32(base.Ui32(v936) >> (uint(v924) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 0, 8))) = v920&(v921<<(uint(v926)%64)^v921) | (base.I64_extend_i32_u(v938-int32(base.Ui32(v936)>>(uint(int32(6))%32)))|v911<<(uint(int64(3))%64))<<(uint(v926)%64)
	v950 = v938 + int32(1)
	v953 = int32(base.Ui32(v950)>>(uint(v924)%32)) | v950
	if base.Ui32(int32(8)) <= base.Ui32(v953+v923) {
		goto L117
	} else {
		goto L118
	}
L113:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v867)), 8, 8))) = int64(base.Ui64(v859) >> (uint(base.I64_extend_i32_u(int32(61)-v873)) % 64))
	goto L115
L114:
	;
	goto L115
L115:
	;
	v910 = v858 + v901
	goto L112
L116:
	;
	v965 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(40))), 0, 8)))
	v973 = v962 & int32(-8)
	v974 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 8)))
	v975 = int64(-1)
	v977 = v962 & int32(7)
	v978 = int32(3)
	v979 = v977 << (uint(v978) % 32)
	v980 = base.I64_extend_i32_u(v979)
	v990 = int32(66) - base.I32_wrap_i64(base.I64_clz(v965|int64(1)))
	v992 = int32(base.Ui32(v990) >> (uint(v978) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 0, 8))) = v974&(v975<<(uint(v980)%64)^v975) | (base.I64_extend_i32_u(v992-int32(base.Ui32(v990)>>(uint(int32(6))%32)))|v965<<(uint(int64(3))%64))<<(uint(v980)%64)
	v1004 = v992 + int32(1)
	v1007 = int32(base.Ui32(v1004)>>(uint(v978)%32)) | v1004
	if base.Ui32(int32(8)) <= base.Ui32(v1007+v977) {
		goto L121
	} else {
		goto L122
	}
L117:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v919)), 8, 8))) = int64(base.Ui64(v911) >> (uint(base.I64_extend_i32_u(int32(61)-v925)) % 64))
	goto L119
L118:
	;
	goto L119
L119:
	;
	v962 = v910 + v953
	goto L116
L120:
	;
	v1019 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v802+int32(48))), 0, 8)))
	v1027 = v1016 & int32(-8)
	v1028 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 8)))
	v1029 = int64(-1)
	v1031 = v1016 & int32(7)
	v1032 = int32(3)
	v1033 = v1031 << (uint(v1032) % 32)
	v1034 = base.I64_extend_i32_u(v1033)
	v1044 = int32(66) - base.I32_wrap_i64(base.I64_clz(v1019|int64(1)))
	v1046 = int32(base.Ui32(v1044) >> (uint(v1032) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 0, 8))) = v1028&(v1029<<(uint(v1034)%64)^v1029) | (base.I64_extend_i32_u(v1046-int32(base.Ui32(v1044)>>(uint(int32(6))%32)))|v1019<<(uint(int64(3))%64))<<(uint(v1034)%64)
	v1058 = v1046 + int32(1)
	v1061 = int32(base.Ui32(v1058)>>(uint(v1032)%32)) | v1058
	if base.Ui32(int32(8)) <= base.Ui32(v1061+v1031) {
		goto L125
	} else {
		goto L126
	}
L121:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v973)), 8, 8))) = int64(base.Ui64(v965) >> (uint(base.I64_extend_i32_u(int32(61)-v979)) % 64))
	goto L123
L122:
	;
	goto L123
L123:
	;
	v1016 = v962 + v1007
	goto L120
L124:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v129)), 12, 4))) = v1070
	if v518 != 0 {
		goto L128
	} else {
		goto L129
	}
L125:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1027)), 8, 8))) = int64(base.Ui64(v1019) >> (uint(base.I64_extend_i32_u(int32(61)-v1033)) % 64))
	goto L127
L126:
	;
	goto L127
L127:
	;
	v1070 = v1016 + v1061
	goto L124
L128:
	;
	v1072 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v518)), 56, 4)))
	if v1072 != 0 {
		v1183 = v1070
		goto L39
	} else {
		goto L131
	}
L129:
	;
	goto L130
L130:
	;
	v1073 = int64(0)
	v1081 = v1070 & int32(-8)
	v1082 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 0, 8)))
	v1083 = int64(-1)
	v1085 = v1070 & int32(7)
	v1086 = int32(3)
	v1087 = v1085 << (uint(v1086) % 32)
	v1088 = base.I64_extend_i32_u(v1087)
	v1098 = int32(66) - base.I32_wrap_i64(base.I64_clz(int64(1)))
	v1100 = int32(base.Ui32(v1098) >> (uint(v1086) % 32))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 0, 8))) = v1082&(v1083<<(uint(v1088)%64)^v1083) | (base.I64_extend_i32_u(v1100-int32(base.Ui32(v1098)>>(uint(int32(6))%32)))|v1073)<<(uint(v1088)%64)
	v1112 = v1100 + int32(1)
	v1115 = int32(base.Ui32(v1112)>>(uint(v1086)%32)) | v1112
	if base.Ui32(int32(8)) <= base.Ui32(v1115+v1085) {
		goto L133
	} else {
		goto L134
	}
L131:
	;
	goto L130
L132:
	;
	v1181 = v1070 + v1115
	goto L79
L133:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1081)), 8, 8))) = int64(base.Ui64(v1073) >> (uint(base.I64_extend_i32_u(int32(61)-v1087)) % 64))
	goto L135
L134:
	;
	goto L135
L135:
	;
	goto L132
L136:
	;
	v1181 = v162 + v1167
	goto L79
L137:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133)), 8, 8))) = int64(base.Ui64(v1125) >> (uint(base.I64_extend_i32_u(int32(61)-v1139)) % 64))
	goto L139
L138:
	;
	goto L139
L139:
	;
	goto L136
L140:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8487119), int32(8704395), int32(442))
	mBase = m.M
	v1250 = m.ExcPending
	if v1250 != 0 {
		goto L6
	} else {
		goto L155
	}
L141:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8519471), int32(8704395), int32(437))
	mBase = m.M
	v1245 = m.ExcPending
	if v1245 != 0 {
		goto L6
	} else {
		goto L154
	}
L142:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27612428, 0, 4)))
	v1197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 56, 4)))
	if v1198 != 0 {
		goto L146
	} else {
		goto L147
	}
L143:
	;
	goto L144
L144:
	;
	v1232 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 4, 4)))
	v1234 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 8)))
	v1236 = F_reinit_io_cache(m, v1232, int32(1), v1234, int32(0))
	mBase = m.M
	v1237 = m.ExcPending
	if v1237 != 0 {
		goto L6
	} else {
		goto L152
	}
L145:
	;
	if v1227 != 0 {
		goto L141
	} else {
		goto L151
	}
L146:
	;
	v1199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 24, 8)))
	v1200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 4)))
	v1205 = v159 + int32(40) + v1198<<(uint(int32(5))%32)
	v1206 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 16, 8)))
	v1209 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 32, 8)))
	v1210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 0, 8)))
	v1211 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1205)), 8, 8)))
	v1212 = F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m, v1196, v1197, v1199, v1200, v1206+int64(1), v1199, v1209, v1210, v1211)
	mBase = m.M
	v1213 = m.ExcPending
	if v1213 != 0 {
		goto L6
	} else {
		goto L149
	}
L147:
	;
	goto L148
L148:
	;
	v1216 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	v1217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v159)), 40, 4)))
	v1218 = int64(0)
	v1223 = F__ZN12ibb_xid_hash7add_xidEPK5xid_tyP7LF_PINSyyyyy(m, v1196, v1197, v1216, v1217, v1218, v1218, v1218, v1218, v1218)
	mBase = m.M
	v1224 = m.ExcPending
	if v1224 != 0 {
		goto L6
	} else {
		goto L150
	}
L149:
	;
	v1227 = v1212
	goto L145
L150:
	;
	v1227 = v1223
	goto L145
L151:
	;
	goto L144
L152:
	;
	if v1236 != 0 {
		goto L140
	} else {
		goto L153
	}
L153:
	;
	m.G0 = v129 + int32(16)
	goto L35
L154:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L155:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L156:
	;
	v1255 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	if v1255 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L157:
	;
	v1287 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, int32(27587336), int32(0), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8))) = v1287
	v1290 = int32(3)
	v1295 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, base.I32_wrap_i64(v1287)&v1290<<(uint(v1290)%32), int32(27587392), 8)))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 8, 8))) = v1295
	m.G0 = v19 + int32(176)
	return
L158:
	;
	v1258 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 64, 1))))
	if v1258 != int32(1) {
		goto L157
	} else {
		goto L159
	}
L159:
	;
	v1261 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 24, 8)))
	v1262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1255)), 40, 4)))
	v1264 = F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb(m, v1261, v1262, int32(0))
	mBase = m.M
	v1265 = m.ExcPending
	if v1265 != 0 {
		goto L6
	} else {
		goto L160
	}
L160:
	;
	v1266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	v1267 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 64, 1))) = uint8(v1267)
	v1269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1266)), 52, 4)))
	if v1269 == v1267 {
		goto L157
	} else {
		goto L161
	}
L161:
	;
	v1272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 64, 1))))
	if v1272 != int32(1) {
		goto L157
	} else {
		goto L162
	}
L162:
	;
	v1275 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 24, 8)))
	v1276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1269)), 40, 4)))
	v1278 = F__ZN17ibb_file_oob_refs11oob_ref_decEyP7LF_PINSb(m, v1275, v1276, int32(0))
	mBase = m.M
	v1279 = m.ExcPending
	if v1279 != 0 {
		goto L6
	} else {
		goto L163
	}
L163:
	;
	v1280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v132)), 12, 4)))
	v1281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1280)), 52, 4)))
	v1282 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1281)), 64, 1))) = uint8(v1282)
	goto L157
}
func F__ZL25row_purge_reposition_pcur14btr_latch_modeP12purge_node_tP5mtr_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	v7 = l1 + int32(104)
	v8 = int32(1)
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
	if v9 == v8 {
		v12 = F__ZN10btr_pcur_t16restore_positionE14btr_latch_modeP5mtr_t(m, v7, l0, l2)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(base.B2i32(v12 == int32(0)))
			if v12 != 0 {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
				if v32 == int32(0) {
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v36 == int32(0) {
					} else {
						v40 = F_malloc_usable_size(m, v32)
						mBase = m.M
						v43 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v40))
					}
				}
				F_dlfree(m, v32)
				mBase = m.M
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
				if v45 != 0 {
					F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v45, int32(1))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v49
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = int64(34359738368)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v49
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
						v63 = v61
						return v63
					}
				} else {
					v49 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = int64(34359738368)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v49
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
					v63 = v61
					return v63
				}
			} else {
				v63 = v8
				return v63
			}
		}
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 4)))
		v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4)))
		v21 = F__Z21row_search_on_row_refP10btr_pcur_t14btr_latch_modePK12dict_table_tPK8dtuple_tP5mtr_t(m, v7, l0, v19, v20, l2)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))) = uint8(v21)
			if v21 == int32(0) {
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
				if v32 == int32(0) {
				} else {
					v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
					if v36 == int32(0) {
					} else {
						v40 = F_malloc_usable_size(m, v32)
						mBase = m.M
						v43 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v40))
					}
				}
				F_dlfree(m, v32)
				mBase = m.M
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
				if v45 != 0 {
					F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v45, int32(1))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v49
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = int64(34359738368)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v49
						v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
						v63 = v61
						return v63
					}
				} else {
					v49 = int32(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v49
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = int64(34359738368)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v49
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v49
					v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
					v63 = v61
					return v63
				}
			} else {
				F__Z23btr_pcur_store_positionP10btr_pcur_tP5mtr_t(m, v7)
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v29 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
					if v29 != 0 {
						v63 = int32(1)
						return v63
					} else {
						v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 196, 4)))
						if v32 == int32(0) {
						} else {
							v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
							if v36 == int32(0) {
							} else {
								v40 = F_malloc_usable_size(m, v32)
								mBase = m.M
								v43 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v40))
							}
						}
						F_dlfree(m, v32)
						mBase = m.M
						v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 4)))
						if v45 != 0 {
							F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v45, int32(1))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								v49 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v49
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = int64(34359738368)
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v49
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v49
								v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
								v63 = v61
								return v63
							}
						} else {
							v49 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 4))) = v49
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = int64(34359738368)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 192, 8))) = int64(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 184, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v49
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v49
							v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 66, 1))))
							v63 = v61
							return v63
						}
					}
				}
			}
		}
	}
}
func F__ZL25set_engine_all_partitionsP14partition_infoP10handlerton(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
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
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	v12 = l0 + int32(16)
	v13 = int32(0)
	for {
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 80, 4))) = l1
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 320, 4)))
		if v18 != 0 {
			v24 = v16 + int32(4)
			v27 = int32(0)
			for {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 80, 4))) = l1
				v32 = v27 + int32(1)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4)))
				if base.Ui32(v32) < base.Ui32(v33) {
					v24 = v28
					v27 = v32
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		v42 = v13 + int32(1)
		v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4)))
		if base.Ui32(v42) < base.Ui32(v43) {
			v12 = v15
			v13 = v42
			continue
		} else {
			break
		}
		break
	}
	return
}
func F__ZL25xa_recover_callback_shortPvS_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int64
	_ = v28
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if v5 == int32(2) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 56, 4)))
		m.T0[v11].(func(*base.Module, int32))(m, l1)
		mBase = m.M
		v15 = m.ExcPending
		if v15 != 0 {
			return int32(0)
		} else {
			v16 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))))
			v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 76, 4)))
			v20 = m.T0[v19].(func(*base.Module, int32, int64, int32) int32)(m, l1, v16, int32(0))
			mBase = m.M
			v21 = m.ExcPending
			if v21 != 0 {
				return int32(0)
			} else {
				v22 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))))
				v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 76, 4)))
				v26 = m.T0[v25].(func(*base.Module, int32, int64, int32) int32)(m, l1, v22, int32(0))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					v28 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))))
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 76, 4)))
					v32 = m.T0[v31].(func(*base.Module, int32, int64, int32) int32)(m, l1, v28, int32(0))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						return int32(0)
					} else {
						v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2488, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 84, 4)))
						v42 = m.T0[v41].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l0+int32(24), v8+v9, int32(18519724), v39)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 40, 4)))
							v47 = m.T0[v46].(func(*base.Module, int32) int32)(m, l1)
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								if v47 != 0 {
									v53 = int32(1)
								} else {
									v53 = int32(0)
								}
								return v53
							}
						}
					}
				}
			}
		}
	} else {
		v53 = int32(0)
		return v53
	}
}

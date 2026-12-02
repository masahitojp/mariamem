package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZL28fix_sql_log_bin_after_updateP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2453, 1))))
	if v9 != 0 {
		v10 = int64(262144)
	} else {
		v10 = int64(0)
	}
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1904, 8))) = v4&int64(-262145) | v10
	return int32(0)
}
func F__ZL28i_s_cmp_per_index_reset_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZL26i_s_cmp_per_index_fill_lowP3THDP10TABLE_LISTP4Itemm(m, l0, l1, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}
func F__ZL28innodb_enable_monitor_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var v7 int32
	_ = v7
	F__ZL21innodb_monitor_updateP3THDPvPKv12mon_option_t(m, l0, l2, l3, int32(1))
	v7 = m.ExcPending
	if v7 != 0 {
		return
	} else {
		return
	}
}
func F__ZL28innodb_ft_aux_table_validateP3THDP16st_mysql_sys_varPvP14st_mysql_value(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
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
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	v8 = m.G0
	v10 = v8 - int32(96)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = int32(80)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v19 = m.T0[v18].(func(*base.Module, int32, int32, int32) int32)(m, l3, v10+int32(16), v10+int32(12))
	mBase = m.M
	v22 = m.ExcPending
	if v22 != 0 {
		return int32(0)
	} else {
		if v19 != 0 {
			v25 = int32(0)
			v29 = base.AtomicRmwCmpxchg32(m, int32(18739648), v25, v25, int32(2147483647))
			if v29 != 0 {
				F__ZN10dict_sys_t9lock_waitEv(m)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					v42 = int32(1)
					v45 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v19, v42, int32(0))
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return int32(0)
					} else {
						if v45 != 0 {
							v47 = int32(1)
							v49 = base.AtomicRmwSub32(m, v45, int32(352), v47)
							v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(38))), 0, 1))))
							if v52&v47 != 0 {
								v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
								v56 = v55
							} else {
								v56 = int64(0)
							}
							v57 = int32(18739648)
							for {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
								v69 = int32(1)
								v73 = v68 & int32(2147483647)
								if v73 != v69 {
									v76 = v68 - v69
								} else {
									v76 = int32(0)
								}
								if v73 != int32(2147483647) {
									v80 = v76
								} else {
									v80 = int32(0)
								}
								v82 = base.AtomicRmwCmpxchg32(m, v57, int32(0), v68, v80)
								if v82 != v68 {
									continue
								} else {
									break
								}
								break
							}
							if v80 != 0 {
							} else {
								v84 = int32(0)
								if base.B2i32(v67 == v84)&base.B2i32(v84 <= v68) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v57, v73)
									mBase = m.M
								}
							}
							if v56 == int64(0) {
								v142 = v42
								m.G0 = v10 + int32(96)
								return v142
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744424, 0, 8))) = v56
								if v10+int32(16) == v19 {
									v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
									v138 = F_thd_strmake(m, l0, v19, v137)
									mBase = m.M
									v139 = m.ExcPending
									if v139 != 0 {
										return int32(0)
									} else {
										v140 = v138
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v140
										v142 = int32(0)
										m.G0 = v10 + int32(96)
										return v142
									}
								} else {
									v140 = v19
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v140
									v142 = int32(0)
									m.G0 = v10 + int32(96)
									return v142
								}
							}
						} else {
							v93 = int32(18739648)
							for {
								v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
								v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
								v105 = int32(1)
								v109 = v104 & int32(2147483647)
								if v109 != v105 {
									v112 = v104 - v105
								} else {
									v112 = int32(0)
								}
								if v109 != int32(2147483647) {
									v116 = v112
								} else {
									v116 = int32(0)
								}
								v118 = base.AtomicRmwCmpxchg32(m, v93, int32(0), v104, v116)
								if v118 != v104 {
									continue
								} else {
									break
								}
								break
							}
							if v116 != 0 {
							} else {
								v120 = int32(0)
								if base.B2i32(v103 == v120)&base.B2i32(v120 <= v104) != 0 {
								} else {
									F___wasilibc_futex_wake_wasix(m, v93, v109)
									mBase = m.M
								}
							}
							v142 = v42
							m.G0 = v10 + int32(96)
							return v142
						}
					}
				}
			} else {
				v42 = int32(1)
				v45 = F__Z23dict_table_open_on_namePKcb17dict_err_ignore_t(m, v19, v42, int32(0))
				mBase = m.M
				v46 = m.ExcPending
				if v46 != 0 {
					return int32(0)
				} else {
					if v45 != 0 {
						v47 = int32(1)
						v49 = base.AtomicRmwSub32(m, v45, int32(352), v47)
						v52 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45+int32(38))), 0, 1))))
						if v52&v47 != 0 {
							v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 8)))
							v56 = v55
						} else {
							v56 = int64(0)
						}
						v57 = int32(18739648)
						for {
							v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
							v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
							v69 = int32(1)
							v73 = v68 & int32(2147483647)
							if v73 != v69 {
								v76 = v68 - v69
							} else {
								v76 = int32(0)
							}
							if v73 != int32(2147483647) {
								v80 = v76
							} else {
								v80 = int32(0)
							}
							v82 = base.AtomicRmwCmpxchg32(m, v57, int32(0), v68, v80)
							if v82 != v68 {
								continue
							} else {
								break
							}
							break
						}
						if v80 != 0 {
						} else {
							v84 = int32(0)
							if base.B2i32(v67 == v84)&base.B2i32(v84 <= v68) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v57, v73)
								mBase = m.M
							}
						}
						if v56 == int64(0) {
							v142 = v42
							m.G0 = v10 + int32(96)
							return v142
						} else {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744424, 0, 8))) = v56
							if v10+int32(16) == v19 {
								v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
								v138 = F_thd_strmake(m, l0, v19, v137)
								mBase = m.M
								v139 = m.ExcPending
								if v139 != 0 {
									return int32(0)
								} else {
									v140 = v138
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v140
									v142 = int32(0)
									m.G0 = v10 + int32(96)
									return v142
								}
							} else {
								v140 = v19
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v140
								v142 = int32(0)
								m.G0 = v10 + int32(96)
								return v142
							}
						}
					} else {
						v93 = int32(18739648)
						for {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
							v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
							v105 = int32(1)
							v109 = v104 & int32(2147483647)
							if v109 != v105 {
								v112 = v104 - v105
							} else {
								v112 = int32(0)
							}
							if v109 != int32(2147483647) {
								v116 = v112
							} else {
								v116 = int32(0)
							}
							v118 = base.AtomicRmwCmpxchg32(m, v93, int32(0), v104, v116)
							if v118 != v104 {
								continue
							} else {
								break
							}
							break
						}
						if v116 != 0 {
						} else {
							v120 = int32(0)
							if base.B2i32(v103 == v120)&base.B2i32(v120 <= v104) != 0 {
							} else {
								F___wasilibc_futex_wake_wasix(m, v93, v109)
								mBase = m.M
							}
						}
						v142 = v42
						m.G0 = v10 + int32(96)
						return v142
					}
				}
			}
		} else {
			v34 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v34
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27744424, 0, 8))) = int64(0)
			v142 = v34
			m.G0 = v10 + int32(96)
			return v142
		}
	}
}
func F__ZL28innodb_old_blocks_pct_updateP3THDP16st_mysql_sys_varPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	v6 = F___pthread_mutex_unlock(m, int32(27404240))
	mBase = m.M
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v9 = F__Z24buf_LRU_old_ratio_updatejb(m, v7, int32(1))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v12 = F___pthread_mutex_lock(m, int32(27404240))
		mBase = m.M
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27747580, 0, 4))) = v9
		return
	}
}
func F__ZL28row_import_read_cfg_internalPKcP3THDR10row_import(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v140 int32
	_ = v140
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v180 int32
	_ = v180
	var v184 int32
	_ = v184
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v200 int32
	_ = v200
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v237 int32
	_ = v237
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v246 int32
	_ = v246
	var v257 int32
	_ = v257
	var v258 int32
	_ = v258
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v276 int32
	_ = v276
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v312 int32
	_ = v312
	var v316 int32
	_ = v316
	var v320 int32
	_ = v320
	var v323 int32
	_ = v323
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v348 int32
	_ = v348
	var v350 int32
	_ = v350
	var v356 int32
	_ = v356
	var v360 int32
	_ = v360
	var v369 int32
	_ = v369
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v387 int32
	_ = v387
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v402 int32
	_ = v402
	var v405 int32
	_ = v405
	var v406 int32
	_ = v406
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v421 int32
	_ = v421
	var v430 int32
	_ = v430
	var v431 int32
	_ = v431
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v448 int32
	_ = v448
	var v454 int32
	_ = v454
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v469 int32
	_ = v469
	var v492 int32
	_ = v492
	var v511 int32
	_ = v511
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v517 int32
	_ = v517
	var v521 int32
	_ = v521
	var v524 int32
	_ = v524
	var v526 int32
	_ = v526
	var v528 int32
	_ = v528
	var v532 int32
	_ = v532
	var v535 int32
	_ = v535
	var v538 int32
	_ = v538
	var v539 int32
	_ = v539
	var v549 int32
	_ = v549
	var v551 int32
	_ = v551
	var v557 int32
	_ = v557
	var v558 int32
	_ = v558
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v567 int32
	_ = v567
	var v568 int32
	_ = v568
	var v573 int32
	_ = v573
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v581 int32
	_ = v581
	var v582 int32
	_ = v582
	var v584 int32
	_ = v584
	var v585 int64
	_ = v585
	var v589 int32
	_ = v589
	var v598 int32
	_ = v598
	var v600 int32
	_ = v600
	var v605 int32
	_ = v605
	var v606 int32
	_ = v606
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v614 int32
	_ = v614
	var v618 int32
	_ = v618
	var v621 int32
	_ = v621
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v629 int32
	_ = v629
	var v632 int32
	_ = v632
	var v635 int32
	_ = v635
	var v636 int32
	_ = v636
	var v646 int32
	_ = v646
	var v648 int64
	_ = v648
	var v649 int64
	_ = v649
	var v651 int64
	_ = v651
	var v653 int64
	_ = v653
	var v656 int64
	_ = v656
	var v658 int64
	_ = v658
	var v660 int64
	_ = v660
	var v662 int64
	_ = v662
	var v689 int32
	_ = v689
	var v690 int32
	_ = v690
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v698 int32
	_ = v698
	var v702 int32
	_ = v702
	var v705 int32
	_ = v705
	var v707 int32
	_ = v707
	var v709 int32
	_ = v709
	var v713 int32
	_ = v713
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v720 int32
	_ = v720
	var v730 int32
	_ = v730
	var v732 int32
	_ = v732
	var v738 int32
	_ = v738
	var v742 int32
	_ = v742
	var v744 int32
	_ = v744
	var v754 int32
	_ = v754
	var v755 int32
	_ = v755
	var v756 int32
	_ = v756
	var v759 int32
	_ = v759
	var v761 int32
	_ = v761
	var v765 int32
	_ = v765
	var v767 int32
	_ = v767
	var v781 int32
	_ = v781
	var v786 int32
	_ = v786
	var v788 int32
	_ = v788
	var v794 int32
	_ = v794
	var v803 int32
	_ = v803
	var v811 int32
	_ = v811
	var v819 int32
	_ = v819
	var v834 int32
	_ = v834
	var v839 int32
	_ = v839
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v853 int32
	_ = v853
	var v855 int32
	_ = v855
	var v861 int32
	_ = v861
	var v862 int32
	_ = v862
	var v868 int32
	_ = v868
	var v870 int32
	_ = v870
	var v871 int32
	_ = v871
	var v876 int32
	_ = v876
	var v877 int32
	_ = v877
	var v892 int32
	_ = v892
	var v897 int32
	_ = v897
	var v905 int32
	_ = v905
	var v906 int32
	_ = v906
	var v909 int32
	_ = v909
	var v910 int32
	_ = v910
	var v914 int32
	_ = v914
	var v918 int32
	_ = v918
	var v921 int32
	_ = v921
	var v923 int32
	_ = v923
	var v925 int32
	_ = v925
	var v929 int32
	_ = v929
	var v932 int32
	_ = v932
	var v935 int32
	_ = v935
	var v936 int32
	_ = v936
	var v946 int32
	_ = v946
	var v948 int32
	_ = v948
	var v949 int32
	_ = v949
	var v952 int32
	_ = v952
	var v954 int32
	_ = v954
	var v960 int32
	_ = v960
	var v964 int32
	_ = v964
	var v971 int32
	_ = v971
	var v976 int32
	_ = v976
	var v979 int32
	_ = v979
	var v981 int32
	_ = v981
	var v996 int32
	_ = v996
	var v1005 int32
	_ = v1005
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1021 int32
	_ = v1021
	var v1022 int32
	_ = v1022
	var v1023 int32
	_ = v1023
	var v1036 int32
	_ = v1036
	var v1046 int32
	_ = v1046
	var v1055 int32
	_ = v1055
	var v1059 int32
	_ = v1059
	var v1062 int32
	_ = v1062
	var v1073 int32
	_ = v1073
	var v1076 int32
	_ = v1076
	var v1077 int32
	_ = v1077
	var v1086 int32
	_ = v1086
	var v1089 int32
	_ = v1089
	var v1090 int32
	_ = v1090
	var v1092 int32
	_ = v1092
	var v1093 int32
	_ = v1093
	var v1096 int32
	_ = v1096
	var v1098 int32
	_ = v1098
	var v1104 int32
	_ = v1104
	var v1107 int32
	_ = v1107
	var v1108 int32
	_ = v1108
	var v1109 int32
	_ = v1109
	var v1113 int32
	_ = v1113
	var v1122 int32
	_ = v1122
	var v1126 int32
	_ = v1126
	var v1134 int32
	_ = v1134
	var v1135 int32
	_ = v1135
	var v1141 int32
	_ = v1141
	var v1147 int32
	_ = v1147
	var v1150 int32
	_ = v1150
	var v1151 int32
	_ = v1151
	var v1152 int32
	_ = v1152
	var v1156 int32
	_ = v1156
	var v1166 int32
	_ = v1166
	var v1172 int32
	_ = v1172
	var v1173 int32
	_ = v1173
	var v1179 int32
	_ = v1179
	var v1184 int32
	_ = v1184
	var v1200 int32
	_ = v1200
	var v1207 int32
	_ = v1207
	var v1211 int32
	_ = v1211
	var v1214 int32
	_ = v1214
	var v1225 int32
	_ = v1225
	var v1228 int32
	_ = v1228
	var v1229 int32
	_ = v1229
	var v1240 int32
	_ = v1240
	var v1245 int32
	_ = v1245
	var v1260 int32
	_ = v1260
	var v1262 int32
	_ = v1262
	var v1268 int32
	_ = v1268
	var v1269 int32
	_ = v1269
	var v1272 int32
	_ = v1272
	var v1273 int32
	_ = v1273
	var v1277 int32
	_ = v1277
	var v1281 int32
	_ = v1281
	var v1284 int32
	_ = v1284
	var v1286 int32
	_ = v1286
	var v1288 int32
	_ = v1288
	var v1292 int32
	_ = v1292
	var v1295 int32
	_ = v1295
	var v1298 int32
	_ = v1298
	var v1299 int32
	_ = v1299
	var v1309 int32
	_ = v1309
	var v1311 int32
	_ = v1311
	var v1317 int32
	_ = v1317
	var v1321 int32
	_ = v1321
	var v1330 int32
	_ = v1330
	var v1339 int32
	_ = v1339
	var v1346 int32
	_ = v1346
	var v1348 int32
	_ = v1348
	var v1349 int32
	_ = v1349
	var v1363 int32
	_ = v1363
	var v1370 int32
	_ = v1370
	var v1375 int32
	_ = v1375
	var v1376 int32
	_ = v1376
	var v1388 int32
	_ = v1388
	var v1389 int32
	_ = v1389
	var v1390 int32
	_ = v1390
	var v1391 int32
	_ = v1391
	var v1395 int32
	_ = v1395
	var v1399 int32
	_ = v1399
	var v1402 int32
	_ = v1402
	var v1404 int32
	_ = v1404
	var v1406 int32
	_ = v1406
	var v1410 int32
	_ = v1410
	var v1413 int32
	_ = v1413
	var v1416 int32
	_ = v1416
	var v1417 int32
	_ = v1417
	var v1428 int32
	_ = v1428
	var v1430 int32
	_ = v1430
	var v1436 int32
	_ = v1436
	var v1437 int32
	_ = v1437
	var v1442 int32
	_ = v1442
	var v1443 int32
	_ = v1443
	var v1449 int32
	_ = v1449
	var v1450 int32
	_ = v1450
	var v1452 int32
	_ = v1452
	var v1453 int64
	_ = v1453
	var v1457 int32
	_ = v1457
	var v1459 int64
	_ = v1459
	var v1460 int64
	_ = v1460
	var v1462 int64
	_ = v1462
	var v1464 int64
	_ = v1464
	var v1467 int64
	_ = v1467
	var v1469 int64
	_ = v1469
	var v1471 int64
	_ = v1471
	var v1473 int64
	_ = v1473
	var v1496 int32
	_ = v1496
	var v1497 int32
	_ = v1497
	var v1500 int32
	_ = v1500
	var v1502 int32
	_ = v1502
	var v1508 int32
	_ = v1508
	var v1520 int32
	_ = v1520
	var v1532 int32
	_ = v1532
	var v1544 int32
	_ = v1544
	var v1556 int32
	_ = v1556
	var v1568 int32
	_ = v1568
	var v1580 int32
	_ = v1580
	var v1592 int32
	_ = v1592
	var v1602 int32
	_ = v1602
	var v1614 int32
	_ = v1614
	var v1617 int32
	_ = v1617
	var v1618 int32
	_ = v1618
	var v1625 int32
	_ = v1625
	var v1628 int32
	_ = v1628
	var v1629 int32
	_ = v1629
	var v1630 int32
	_ = v1630
	var v1634 int32
	_ = v1634
	var v1643 int32
	_ = v1643
	var v1646 int32
	_ = v1646
	var v1655 int32
	_ = v1655
	var v1656 int32
	_ = v1656
	var v1662 int32
	_ = v1662
	var v1668 int32
	_ = v1668
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1673 int32
	_ = v1673
	var v1677 int32
	_ = v1677
	var v1687 int32
	_ = v1687
	var v1690 int32
	_ = v1690
	var v1693 int64
	_ = v1693
	var v1694 int32
	_ = v1694
	var v1698 int32
	_ = v1698
	var v1700 int32
	_ = v1700
	var v1701 int32
	_ = v1701
	var v1711 int32
	_ = v1711
	var v1714 int32
	_ = v1714
	var v1715 int32
	_ = v1715
	var v1722 int32
	_ = v1722
	var v1731 int32
	_ = v1731
	var v1738 int32
	_ = v1738
	var v1739 int32
	_ = v1739
	var v1742 int32
	_ = v1742
	var v1743 int32
	_ = v1743
	var v1747 int32
	_ = v1747
	var v1751 int32
	_ = v1751
	var v1754 int32
	_ = v1754
	var v1756 int32
	_ = v1756
	var v1758 int32
	_ = v1758
	var v1762 int32
	_ = v1762
	var v1765 int32
	_ = v1765
	var v1768 int32
	_ = v1768
	var v1769 int32
	_ = v1769
	var v1779 int32
	_ = v1779
	var v1785 int32
	_ = v1785
	var v1786 int32
	_ = v1786
	var v1787 int32
	_ = v1787
	var v1792 int32
	_ = v1792
	var v1805 int32
	_ = v1805
	var v1807 int32
	_ = v1807
	var v1811 int32
	_ = v1811
	var v1818 int32
	_ = v1818
	var v1823 int32
	_ = v1823
	var v1825 int32
	_ = v1825
	var v1835 int32
	_ = v1835
	var v1844 int32
	_ = v1844
	var v1848 int32
	_ = v1848
	var v1851 int32
	_ = v1851
	var v1862 int32
	_ = v1862
	var v1865 int32
	_ = v1865
	var v1866 int32
	_ = v1866
	var v1877 int32
	_ = v1877
	var v1880 int32
	_ = v1880
	var v1881 int32
	_ = v1881
	var v1888 int32
	_ = v1888
	var v1891 int32
	_ = v1891
	var v1892 int32
	_ = v1892
	var v1893 int32
	_ = v1893
	var v1897 int32
	_ = v1897
	var v1909 int32
	_ = v1909
	var v1913 int32
	_ = v1913
	var v1918 int32
	_ = v1918
	var v1919 int32
	_ = v1919
	var v1925 int32
	_ = v1925
	var v1931 int32
	_ = v1931
	var v1934 int32
	_ = v1934
	var v1935 int32
	_ = v1935
	var v1936 int32
	_ = v1936
	var v1940 int32
	_ = v1940
	var v1950 int32
	_ = v1950
	var v1955 int32
	_ = v1955
	var v1976 int32
	_ = v1976
	var v1977 int32
	_ = v1977
	var v1983 int32
	_ = v1983
	var v1999 int32
	_ = v1999
	var v2006 int32
	_ = v2006
	var v2010 int32
	_ = v2010
	var v2013 int32
	_ = v2013
	var v2024 int32
	_ = v2024
	var v2027 int32
	_ = v2027
	var v2028 int32
	_ = v2028
	var v2039 int32
	_ = v2039
	var v2056 int32
	_ = v2056
	var v2063 int32
	_ = v2063
	var v2067 int32
	_ = v2067
	var v2070 int32
	_ = v2070
	var v2081 int32
	_ = v2081
	var v2084 int32
	_ = v2084
	var v2085 int32
	_ = v2085
	var v2096 int32
	_ = v2096
	var v2099 int32
	_ = v2099
	var v2104 int32
	_ = v2104
	var v2150 int32
	_ = v2150
	var v2157 int32
	_ = v2157
	var v2161 int32
	_ = v2161
	var v2164 int32
	_ = v2164
	var v2175 int32
	_ = v2175
	var v2178 int32
	_ = v2178
	var v2179 int32
	_ = v2179
	var v2190 int32
	_ = v2190
	var v2192 int32
	_ = v2192
	var v2207 int32
	_ = v2207
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	v4 = int32(0)
	v16 = m.G0
	v18 = v16 - int32(1264)
	m.G0 = v18
	v21 = F_fopen(m, l0, int32(8707508))
	mBase = m.M
	v24 = m.ExcPending
	if v24 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v26 = base.B2i32(v21 == int32(0))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 52, 1))) = uint8(v26)
	if v21 == int32(0) {
		goto L4
	} else {
		goto L5
	}
L3:
	;
	m.G0 = v18 + int32(1264)
	return v2209
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 16, 4))) = l0
	v37 = F_snprintf(m, v18+int32(224), int32(1024), int32(8558761), v18+int32(16))
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v81 = F_fread(m, v18+int32(1252), int32(1), int32(4), v21)
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L1
	} else {
		goto L17
	}
L7:
	;
	v39 = m.G1
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 0, 4)))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v44 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 4, 4))) = v66
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4))) = v40
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 8, 4))) = v18 + int32(224)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(1), int32(1810), v18)
	mBase = m.M
	v75 = m.ExcPending
	if v75 != 0 {
		goto L1
	} else {
		goto L15
	}
L9:
	;
	v48 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v48
	v51 = v48
	goto L11
L10:
	;
	v51 = v44
	goto L11
L11:
	;
	v53 = v40 >> (uint(int32(31)) % 32)
	v55 = v40 ^ v53 - v53
	if base.Ui32(v55) <= base.Ui32(int32(79)) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v59 = v55
	goto L14
L13:
	;
	v59 = int32(0)
	goto L14
L14:
	;
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59<<(uint(int32(1))%32))), 8390192, 2))))
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 20, 4)))
	v66 = F___lctrans_impl(m, v62+int32(8388608), v65)
	mBase = m.M
	goto L8
L15:
	;
	v2209 = int32(1000)
	goto L3
L16:
	;
	v2207 = F_fclose(m, v21)
	mBase = m.M
	v2208 = m.ExcPending
	if v2208 != 0 {
		goto L1
	} else {
		goto L463
	}
L17:
	;
	if v81 != int32(4) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v85 = m.G1
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 0, 4)))
	v90 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v90 == int32(0) {
		goto L22
	} else {
		goto L23
	}
L19:
	;
	goto L20
L20:
	;
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1252, 4)))
	if v124 == int32(16777216) {
		goto L32
	} else {
		goto L33
	}
L21:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 216, 4))) = int32(8840703)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 212, 4))) = v112
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 208, 4))) = v86
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(208))
	mBase = m.M
	v122 = m.ExcPending
	if v122 != 0 {
		goto L1
	} else {
		goto L28
	}
L22:
	;
	v94 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v94
	v97 = v94
	goto L24
L23:
	;
	v97 = v90
	goto L24
L24:
	;
	v99 = v86 >> (uint(int32(31)) % 32)
	v101 = v86 ^ v99 - v99
	if base.Ui32(v101) <= base.Ui32(int32(79)) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v105 = v101
	goto L27
L26:
	;
	v105 = int32(0)
	goto L27
L27:
	;
	v108 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v105<<(uint(int32(1))%32))), 8390192, 2))))
	v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 20, 4)))
	v112 = F___lctrans_impl(m, v108+int32(8388608), v111)
	mBase = m.M
	goto L21
L28:
	;
	v2192 = int32(100)
	goto L16
L29:
	;
	v2150 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2150)), 0, 4))) = int32(28)
	v2157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v2157 == int32(0) {
		goto L456
	} else {
		goto L457
	}
L30:
	;
	v2192 = int32(11)
	goto L16
L31:
	;
	F__ZN2ib4infoD2Ev(m, v557)
	mBase = m.M
	v600 = m.ExcPending
	if v600 != 0 {
		goto L1
	} else {
		goto L151
	}
L32:
	;
	v131 = F_fread(m, v18+int32(1256), int32(1), int32(4), v21)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 192, 4))) = int32(8560596)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1235), v18+int32(192))
	mBase = m.M
	v598 = m.ExcPending
	if v598 != 0 {
		goto L1
	} else {
		goto L150
	}
L35:
	;
	if v131 != int32(4) {
		goto L36
	} else {
		goto L37
	}
L36:
	;
	v135 = m.G1
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135)), 0, 4)))
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v140 == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	goto L38
L38:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1256, 4)))
	v180 = int32(8)
	v184 = int32(base.Ui32((v174^base.I32_rotr(v174, int32(16)))&int32(-16711936))>>(uint(v180)%32)) ^ base.I32_rotr(v174, v180)
	if base.Ui32(v184-int32(257)) <= base.Ui32(int32(-257)) {
		goto L47
	} else {
		goto L48
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 184, 4))) = int32(8842837)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 180, 4))) = v162
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 176, 4))) = v136
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(176))
	mBase = m.M
	v172 = m.ExcPending
	if v172 != 0 {
		goto L1
	} else {
		goto L46
	}
L40:
	;
	v144 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v144
	v147 = v144
	goto L42
L41:
	;
	v147 = v140
	goto L42
L42:
	;
	v149 = v136 >> (uint(int32(31)) % 32)
	v151 = v136 ^ v149 - v149
	if base.Ui32(v151) <= base.Ui32(int32(79)) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v155 = v151
	goto L45
L44:
	;
	v155 = int32(0)
	goto L45
L45:
	;
	v158 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155<<(uint(int32(1))%32))), 8390192, 2))))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v147)), 20, 4)))
	v162 = F___lctrans_impl(m, v158+int32(8388608), v161)
	mBase = m.M
	goto L39
L46:
	;
	v2192 = int32(100)
	goto L16
L47:
	;
	v193 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v193 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L48:
	;
	goto L49
L49:
	;
	v229 = F__ZnwmRKSt9nothrow_t(m, v184, int32(16486836))
	mBase = m.M
	v230 = m.ExcPending
	if v230 != 0 {
		goto L1
	} else {
		goto L58
	}
L50:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 40, 4))) = int32(8842885)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 36, 4))) = v215
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 32, 4))) = int32(0)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(32))
	mBase = m.M
	v226 = m.ExcPending
	if v226 != 0 {
		goto L1
	} else {
		goto L57
	}
L51:
	;
	v197 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v197
	v200 = v197
	goto L53
L52:
	;
	v200 = v193
	goto L53
L53:
	;
	goto L54
L54:
	;
	goto L56
L56:
	;
	v211 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v200)), 20, 4)))
	v215 = F___lctrans_impl(m, v211+int32(8388608), v214)
	mBase = m.M
	goto L50
L57:
	;
	v2192 = int32(37)
	goto L16
L58:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = v229
	v232 = int32(13)
	if v229 == int32(0) {
		v2192 = v232
		goto L16
	} else {
		goto L59
	}
L59:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v237 < int32(0) {
		goto L62
	} else {
		goto L63
	}
L60:
	;
	if int32(base.Ui32(v246)>>(uint(int32(4))%32))&int32(1) != 0 {
		goto L29
	} else {
		goto L66
	}
L61:
	;
	goto L60
L62:
	;
	v240 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v246 = v240
	goto L61
L63:
	;
	goto L64
L64:
	;
	v241 = F___lockfile(m, v21)
	mBase = m.M
	v242 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v241 == int32(0) {
		v246 = v242
		goto L61
	} else {
		goto L65
	}
L65:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v246 = v242
	goto L61
L66:
	;
	v257 = v184
	v258 = v229
	goto L67
L67:
	;
	v269 = F_fgetc(m, v21)
	mBase = m.M
	v270 = m.ExcPending
	if v270 != 0 {
		goto L1
	} else {
		goto L71
	}
L68:
	;
	if v257 != int32(1) {
		goto L29
	} else {
		goto L80
	}
L69:
	;
	goto L68
L70:
	;
	if v257 == int32(0) {
		goto L29
	} else {
		goto L72
	}
L71:
	;
	switch v269 + int32(1) {
	case 0:
		goto L29
	case 1:
		goto L69
	default:
		goto L70
	}
L72:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v269)
	v276 = int32(1)
	v282 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v282 < int32(0) {
		goto L75
	} else {
		goto L76
	}
L73:
	;
	if int32(base.Ui32(v291)>>(uint(int32(4))%32))&int32(1) == int32(0) {
		v257 = v257 - v276
		v258 = v258 + v276
		goto L67
	} else {
		goto L79
	}
L74:
	;
	goto L73
L75:
	;
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v291 = v285
	goto L74
L76:
	;
	goto L77
L77:
	;
	v286 = F___lockfile(m, v21)
	mBase = m.M
	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v286 == int32(0) {
		v291 = v287
		goto L74
	} else {
		goto L78
	}
L78:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v291 = v287
	goto L74
L79:
	;
	goto L29
L80:
	;
	v301 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 1))) = uint8(v301)
	v307 = F_fread(m, v18+int32(1256), int32(1), int32(4), v21)
	mBase = m.M
	v308 = m.ExcPending
	if v308 != 0 {
		goto L1
	} else {
		goto L81
	}
L81:
	;
	if v307 != int32(4) {
		goto L82
	} else {
		goto L83
	}
L82:
	;
	v311 = m.G1
	v312 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4)))
	v316 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v316 == int32(0) {
		goto L86
	} else {
		goto L87
	}
L83:
	;
	goto L84
L84:
	;
	v350 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1256, 4)))
	v356 = int32(8)
	v360 = int32(base.Ui32((v350^base.I32_rotr(v350, int32(16)))&int32(-16711936))>>(uint(v356)%32)) ^ base.I32_rotr(v350, v356)
	if base.Ui32(v360-int32(656)) <= base.Ui32(int32(-656)) {
		goto L93
	} else {
		goto L94
	}
L85:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 168, 4))) = int32(8842998)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 164, 4))) = v338
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 160, 4))) = v312
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(160))
	mBase = m.M
	v348 = m.ExcPending
	if v348 != 0 {
		goto L1
	} else {
		goto L92
	}
L86:
	;
	v320 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v320
	v323 = v320
	goto L88
L87:
	;
	v323 = v316
	goto L88
L88:
	;
	v325 = v312 >> (uint(int32(31)) % 32)
	v327 = v312 ^ v325 - v325
	if base.Ui32(v327) <= base.Ui32(int32(79)) {
		goto L89
	} else {
		goto L90
	}
L89:
	;
	v331 = v327
	goto L91
L90:
	;
	v331 = int32(0)
	goto L91
L91:
	;
	v334 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v331<<(uint(int32(1))%32))), 8390192, 2))))
	v337 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v323)), 20, 4)))
	v338 = F___lctrans_impl(m, v334+int32(8388608), v337)
	mBase = m.M
	goto L85
L92:
	;
	v2192 = int32(100)
	goto L16
L93:
	;
	v369 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v369 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L94:
	;
	goto L95
L95:
	;
	v405 = F__ZnwmRKSt9nothrow_t(m, v360, int32(16486836))
	mBase = m.M
	v406 = m.ExcPending
	if v406 != 0 {
		goto L1
	} else {
		goto L104
	}
L96:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 72, 4))) = int32(8842960)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 68, 4))) = v391
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 64, 4))) = int32(0)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18-int32(-64))
	mBase = m.M
	v402 = m.ExcPending
	if v402 != 0 {
		goto L1
	} else {
		goto L103
	}
L97:
	;
	v373 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v373
	v376 = v373
	goto L99
L98:
	;
	v376 = v369
	goto L99
L99:
	;
	goto L100
L100:
	;
	goto L102
L102:
	;
	v387 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v376)), 20, 4)))
	v391 = F___lctrans_impl(m, v387+int32(8388608), v390)
	mBase = m.M
	goto L96
L103:
	;
	v2192 = int32(37)
	goto L16
L104:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v405
	if v405 == int32(0) {
		v2192 = v232
		goto L16
	} else {
		goto L105
	}
L105:
	;
	v412 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v412 < int32(0) {
		goto L110
	} else {
		goto L111
	}
L106:
	;
	if v511 != 0 {
		goto L129
	} else {
		goto L130
	}
L107:
	;
	v492 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v492)), 0, 4))) = int32(28)
	v511 = int32(100)
	goto L106
L108:
	;
	if int32(base.Ui32(v421)>>(uint(int32(4))%32))&int32(1) != 0 {
		goto L107
	} else {
		goto L114
	}
L109:
	;
	goto L108
L110:
	;
	v415 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v421 = v415
	goto L109
L111:
	;
	goto L112
L112:
	;
	v416 = F___lockfile(m, v21)
	mBase = m.M
	v417 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v416 == int32(0) {
		v421 = v417
		goto L109
	} else {
		goto L113
	}
L113:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v421 = v417
	goto L109
L114:
	;
	v430 = v360
	v431 = v405
	goto L115
L115:
	;
	v442 = F_fgetc(m, v21)
	mBase = m.M
	v443 = m.ExcPending
	if v443 != 0 {
		goto L1
	} else {
		goto L119
	}
L116:
	;
	goto L107
L117:
	;
	if v430 == int32(0) {
		goto L107
	} else {
		goto L121
	}
L118:
	;
	if v430 != int32(1) {
		goto L107
	} else {
		goto L120
	}
L119:
	;
	switch v442 + int32(1) {
	case 0:
		goto L107
	case 1:
		goto L118
	default:
		goto L117
	}
L120:
	;
	v448 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v448)
	v511 = v448
	goto L106
L121:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v431)), 0, 1))) = uint8(v442)
	v454 = int32(1)
	v460 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v460 < int32(0) {
		goto L124
	} else {
		goto L125
	}
L122:
	;
	if int32(base.Ui32(v469)>>(uint(int32(4))%32))&int32(1) == int32(0) {
		v430 = v430 - v454
		v431 = v431 + v454
		goto L115
	} else {
		goto L128
	}
L123:
	;
	goto L122
L124:
	;
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v469 = v463
	goto L123
L125:
	;
	goto L126
L126:
	;
	v464 = F___lockfile(m, v21)
	mBase = m.M
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v464 == int32(0) {
		v469 = v465
		goto L123
	} else {
		goto L127
	}
L127:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v469 = v465
	goto L123
L128:
	;
	goto L116
L129:
	;
	v512 = m.G1
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v512)), 0, 4)))
	v517 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v517 == int32(0) {
		goto L133
	} else {
		goto L134
	}
L130:
	;
	goto L131
L131:
	;
	v551 = v18 + int32(224)
	base.MemoryFill(m, v551, int32(0), int32(140))
	v557 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v551)
	mBase = m.M
	v558 = m.ExcPending
	if v558 != 0 {
		goto L1
	} else {
		goto L140
	}
L132:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 152, 4))) = int32(8847845)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 148, 4))) = v539
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 144, 4))) = v513
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(144))
	mBase = m.M
	v549 = m.ExcPending
	if v549 != 0 {
		goto L1
	} else {
		goto L139
	}
L133:
	;
	v521 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v521
	v524 = v521
	goto L135
L134:
	;
	v524 = v517
	goto L135
L135:
	;
	v526 = v513 >> (uint(int32(31)) % 32)
	v528 = v513 ^ v526 - v526
	if base.Ui32(v528) <= base.Ui32(int32(79)) {
		goto L136
	} else {
		goto L137
	}
L136:
	;
	v532 = v528
	goto L138
L137:
	;
	v532 = int32(0)
	goto L138
L138:
	;
	v535 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v532<<(uint(int32(1))%32))), 8390192, 2))))
	v538 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v524)), 20, 4)))
	v539 = F___lctrans_impl(m, v535+int32(8388608), v538)
	mBase = m.M
	goto L132
L139:
	;
	v2192 = v511
	goto L16
L140:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1260, 4))) = int32(8910926)
	goto L141
L141:
	;
	v563 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v557, v18+int32(1260))
	mBase = m.M
	v564 = m.ExcPending
	if v564 != 0 {
		goto L143
	} else {
		goto L144
	}
L143:
	;
	v584 = int32(m.ExcTag)
	v585 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v18
	F__ZN2ib4infoD2Ev(m, v557)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L1
	} else {
		goto L149
	}
L144:
	;
	v567 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v563, l2+int32(8))
	mBase = m.M
	v568 = m.ExcPending
	if v568 != 0 {
		goto L143
	} else {
		goto L145
	}
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1260, 4))) = int32(8909998)
	v573 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v567, v18+int32(1260))
	mBase = m.M
	v574 = m.ExcPending
	if v574 != 0 {
		goto L143
	} else {
		goto L146
	}
L146:
	;
	v575 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v573, l2+int32(4))
	mBase = m.M
	v576 = m.ExcPending
	if v576 != 0 {
		goto L143
	} else {
		goto L147
	}
L147:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1260, 4))) = int32(8911146)
	v581 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v575, v18+int32(1260))
	mBase = m.M
	v582 = m.ExcPending
	if v582 != 0 {
		goto L143
	} else {
		goto L148
	}
L148:
	;
	goto L31
L149:
	;
	{
		m.ExcTag = uint32(v584)
		m.ExcVals[0] = uint64(v585)
		m.ExcPending = 1
	}
	goto L1
L150:
	;
	goto L30
L151:
	;
	v605 = F_fread(m, v18+int32(224), int32(1), int32(8), v21)
	mBase = m.M
	v606 = m.ExcPending
	if v606 != 0 {
		goto L1
	} else {
		goto L152
	}
L152:
	;
	if v605 != int32(8) {
		goto L153
	} else {
		goto L154
	}
L153:
	;
	v609 = m.G1
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v609)), 0, 4)))
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v614 == int32(0) {
		goto L157
	} else {
		goto L158
	}
L154:
	;
	goto L155
L155:
	;
	v648 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 224, 8)))
	v649 = int64(56)
	v651 = int64(65280)
	v653 = int64(40)
	v656 = int64(16711680)
	v658 = int64(24)
	v660 = int64(4278190080)
	v662 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8))) = v648<<(uint(v649)%64) | v648&v651<<(uint(v653)%64) | (v648&v656<<(uint(v658)%64) | v648&v660<<(uint(v662)%64)) | (int64(base.Ui64(v648)>>(uint(v662)%64))&v660 | int64(base.Ui64(v648)>>(uint(v658)%64))&v656 | (int64(base.Ui64(v648)>>(uint(v653)%64))&v651 | int64(base.Ui64(v648)>>(uint(v649)%64))))
	v689 = F_fread(m, v18+int32(224), int32(1), int32(12), v21)
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L1
	} else {
		goto L164
	}
L156:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 136, 4))) = int32(8845399)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 132, 4))) = v636
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 128, 4))) = v610
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(128))
	mBase = m.M
	v646 = m.ExcPending
	if v646 != 0 {
		goto L1
	} else {
		goto L163
	}
L157:
	;
	v618 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v618
	v621 = v618
	goto L159
L158:
	;
	v621 = v614
	goto L159
L159:
	;
	v623 = v610 >> (uint(int32(31)) % 32)
	v625 = v610 ^ v623 - v623
	if base.Ui32(v625) <= base.Ui32(int32(79)) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v629 = v625
	goto L162
L161:
	;
	v629 = int32(0)
	goto L162
L162:
	;
	v632 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v629<<(uint(int32(1))%32))), 8390192, 2))))
	v635 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v621)), 20, 4)))
	v636 = F___lctrans_impl(m, v632+int32(8388608), v635)
	mBase = m.M
	goto L156
L163:
	;
	v2192 = int32(100)
	goto L16
L164:
	;
	if v689 != int32(12) {
		goto L165
	} else {
		goto L166
	}
L165:
	;
	v693 = m.G1
	v694 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v693)), 0, 4)))
	v698 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v698 == int32(0) {
		goto L169
	} else {
		goto L170
	}
L166:
	;
	goto L167
L167:
	;
	v732 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 224, 4)))
	v738 = int32(8)
	v742 = int32(base.Ui32((v732^base.I32_rotr(v732, int32(16)))&int32(-16711936))>>(uint(v738)%32)) ^ base.I32_rotr(v732, v738)
	v744 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	if v742 != v744 {
		goto L176
	} else {
		goto L177
	}
L168:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 120, 4))) = int32(8838269)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 116, 4))) = v720
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 112, 4))) = v694
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(112))
	mBase = m.M
	v730 = m.ExcPending
	if v730 != 0 {
		goto L1
	} else {
		goto L175
	}
L169:
	;
	v702 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v702
	v705 = v702
	goto L171
L170:
	;
	v705 = v698
	goto L171
L171:
	;
	v707 = v694 >> (uint(int32(31)) % 32)
	v709 = v694 ^ v707 - v707
	if base.Ui32(v709) <= base.Ui32(int32(79)) {
		goto L172
	} else {
		goto L173
	}
L172:
	;
	v713 = v709
	goto L174
L173:
	;
	v713 = int32(0)
	goto L174
L174:
	;
	v716 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v713<<(uint(int32(1))%32))), 8390192, 2))))
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v705)), 20, 4)))
	v720 = F___lctrans_impl(m, v716+int32(8388608), v719)
	mBase = m.M
	goto L168
L175:
	;
	v2192 = int32(100)
	goto L16
L176:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 100, 4))) = v742
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 96, 4))) = v744
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, l1, int32(2), int32(1808), int32(8424242), v18+int32(96))
	mBase = m.M
	v754 = m.ExcPending
	if v754 != 0 {
		goto L1
	} else {
		goto L179
	}
L177:
	;
	goto L178
L178:
	;
	v755 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 228, 4)))
	v756 = int32(16)
	v759 = int32(-16711936)
	v761 = int32(8)
	v765 = int32(base.Ui32((v755^base.I32_rotr(v755, v756))&v759)>>(uint(v761)%32)) ^ base.I32_rotr(v755, v761)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = v765
	v767 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4))) = int32(base.Ui32((v767^base.I32_rotr(v767, v756))&v759)>>(uint(v761)%32)) ^ base.I32_rotr(v767, v761)
	v781 = v765 & int32(30)
	if v781 != 0 {
		goto L180
	} else {
		goto L181
	}
L179:
	;
	goto L30
L180:
	;
	v786 = int32(512) << (uint(int32(base.Ui32(v781)>>(uint(int32(1))%32))) % 32)
	goto L182
L181:
	;
	v786 = int32(0)
	goto L182
L182:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4))) = v786
	v788 = int32(0)
	if v765&int32(1) == v788 {
		goto L184
	} else {
		goto L185
	}
L183:
	;
	if v839 == int32(0) {
		goto L199
	} else {
		goto L200
	}
L184:
	;
	v794 = v765 & int32(-66)
	v839 = base.B2i32(v794 == int32(0)) | base.B2i32(v794 == int32(12288))
	goto L183
L185:
	;
	goto L186
L186:
	;
	v803 = int32(base.Ui32(v765)>>(uint(int32(1))%32)) & int32(15)
	if v803 != 0 {
		goto L188
	} else {
		goto L189
	}
L187:
	;
	v839 = v834
	goto L183
L188:
	;
	if v765&int32(32) == int32(0) {
		v834 = v788
		goto L187
	} else {
		goto L191
	}
L189:
	;
	goto L190
L190:
	;
	v819 = int32(base.Ui32(v765)>>(uint(int32(8))%32)) & int32(15)
	if base.Ui32(int32(9)) <= base.Ui32(v819-int32(1)) {
		goto L195
	} else {
		goto L196
	}
L191:
	;
	if base.Ui32(int32(5)) < base.Ui32(v803) {
		v834 = v788
		goto L187
	} else {
		goto L192
	}
L192:
	;
	v811 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619108, 0, 4)))
	if base.Ui32(v811) < base.Ui32(v803) {
		v834 = v788
		goto L187
	} else {
		goto L193
	}
L193:
	;
	if base.Ui32(int32(14)) < base.Ui32(v811) {
		v834 = v788
		goto L187
	} else {
		goto L194
	}
L194:
	;
	goto L190
L195:
	;
	if v819 != 0 {
		v834 = v788
		goto L187
	} else {
		goto L198
	}
L196:
	;
	goto L197
L197:
	;
	v834 = base.B2i32(v803 == int32(0)) & int32(base.Ui32(v765)>>(uint(int32(7))%32))
	goto L187
L198:
	;
	v839 = base.B2i32(v765&int32(128) == int32(0))
	goto L183
L199:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 80, 4))) = v765
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, l1, int32(2), int32(1808), int32(8424724), v18+int32(80))
	mBase = m.M
	v849 = m.ExcPending
	if v849 != 0 {
		goto L1
	} else {
		goto L202
	}
L200:
	;
	goto L201
L201:
	;
	v851 = m.G0
	v853 = v851 - int32(80)
	m.G0 = v853
	v855 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if v855 != 0 {
		goto L206
	} else {
		goto L207
	}
L202:
	;
	v2192 = int32(37)
	goto L16
L203:
	;
	m.G0 = v853 + int32(80)
	if v1245 != 0 {
		v2192 = v1245
		goto L16
	} else {
		goto L285
	}
L204:
	;
	v1200 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1200)), 0, 4))) = int32(28)
	v1207 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v1207 == int32(0) {
		goto L278
	} else {
		goto L279
	}
L205:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8813274), int32(8702013), int32(2818))
	mBase = m.M
	v1184 = m.ExcPending
	if v1184 != 0 {
		goto L1
	} else {
		goto L276
	}
L206:
	;
	if base.Ui32(int32(1024)) <= base.Ui32(v855) {
		goto L205
	} else {
		goto L209
	}
L207:
	;
	goto L208
L208:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822371), int32(8702013), int32(2817))
	mBase = m.M
	v1179 = m.ExcPending
	if v1179 != 0 {
		goto L1
	} else {
		goto L275
	}
L209:
	;
	v861 = F__ZnwmRKSt9nothrow_t(m, v855*int32(20), int32(16486836))
	mBase = m.M
	v862 = m.ExcPending
	if v862 != 0 {
		goto L1
	} else {
		goto L210
	}
L210:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4))) = v861
	if v861 == int32(0) {
		goto L211
	} else {
		goto L212
	}
L211:
	;
	v1245 = int32(13)
	goto L203
L212:
	;
	goto L213
L213:
	;
	v868 = v855 << (uint(int32(2)) % 32)
	v870 = F__ZnwmRKSt9nothrow_t(m, v868, int32(16486836))
	mBase = m.M
	v871 = m.ExcPending
	if v871 != 0 {
		goto L1
	} else {
		goto L214
	}
L214:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4))) = v870
	if v870 == int32(0) {
		goto L215
	} else {
		goto L216
	}
L215:
	;
	v1245 = int32(13)
	goto L203
L216:
	;
	goto L217
L217:
	;
	v876 = int32(0)
	v877 = base.B2i32(v868 == v876)
	if v877 == v876 {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	base.MemoryFill(m, v861, int32(0), v868)
	goto L220
L219:
	;
	goto L220
L220:
	;
	if v877 == int32(0) {
		goto L221
	} else {
		goto L222
	}
L221:
	;
	base.MemoryFill(m, v870, int32(0), v868)
	goto L223
L222:
	;
	goto L223
L223:
	;
	v892 = v861
	v897 = v4
	goto L224
L224:
	;
	v905 = F_fread(m, v853+int32(48), int32(1), int32(32), v21)
	mBase = m.M
	v906 = m.ExcPending
	if v906 != 0 {
		goto L1
	} else {
		goto L226
	}
L225:
	;
	v1245 = v1166
	goto L203
L226:
	;
	if v905 != int32(32) {
		goto L227
	} else {
		goto L228
	}
L227:
	;
	v909 = m.G1
	v910 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v909)), 0, 4)))
	v914 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v914 == int32(0) {
		goto L231
	} else {
		goto L232
	}
L228:
	;
	goto L229
L229:
	;
	v948 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 48, 4)))
	v949 = int32(16)
	v952 = int32(-16711936)
	v954 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 0, 4))) = int32(base.Ui32((v948^base.I32_rotr(v948, v949))&v952)>>(uint(v954)%32)) ^ base.I32_rotr(v948, v954)
	v960 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 72, 4)))
	v964 = int32(65280)
	v971 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 68, 4)))
	v976 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 8, 4)))
	v979 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 64, 4)))
	v981 = v979 & int32(-16580608)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 8, 4))) = ((v960^int32(base.Ui32(v960)>>(uint(v949)%32)))&v964^v960)<<(uint(int32(3))%32)&int32(8386560) | (int32(base.Ui32(v971)>>(uint(int32(14))%32))&int32(1024) | (v976&int32(-8388608) | (int32(base.Ui32((v981|base.I32_rotr(v981, v949))&v952)>>(uint(v954)%32)) ^ base.I32_rotr(v981, v954))))
	v996 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 56, 4)))
	v1005 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 55, 1))))
	v1006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 4, 4)))
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 60, 4)))
	v1021 = int32(base.Ui32((v1011^base.I32_rotr(v1011, v949))&v952)>>(uint(v954)%32)) ^ base.I32_rotr(v1011, v954)
	v1022 = int32(5)
	v1023 = base.I32_div_u_s(v1021, v1022)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v892)), 4, 4))) = ((v996^int32(base.Ui32(v996)>>(uint(v949)%32)))&v964^v996)&int32(16776960) | (v1005 | v1006&int32(-1073741824)) | v1023<<(uint(int32(27))%32)&int32(939524096) | (v1021-v1023*v1022)<<(uint(int32(24))%32)
	v1036 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 76, 4)))
	v1046 = int32(base.Ui32((v1036^base.I32_rotr(v1036, v949))&v952)>>(uint(v954)%32)) ^ base.I32_rotr(v1036, v954)
	if base.Ui32(v1046-int32(194)) <= base.Ui32(int32(-194)) {
		goto L238
	} else {
		goto L239
	}
L230:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 40, 4))) = int32(8855933)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 36, 4))) = v936
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 32, 4))) = v910
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v853+int32(32))
	mBase = m.M
	v946 = m.ExcPending
	if v946 != 0 {
		goto L1
	} else {
		goto L237
	}
L231:
	;
	v918 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v918
	v921 = v918
	goto L233
L232:
	;
	v921 = v914
	goto L233
L233:
	;
	v923 = v910 >> (uint(int32(31)) % 32)
	v925 = v910 ^ v923 - v923
	if base.Ui32(v925) <= base.Ui32(int32(79)) {
		goto L234
	} else {
		goto L235
	}
L234:
	;
	v929 = v925
	goto L236
L235:
	;
	v929 = int32(0)
	goto L236
L236:
	;
	v932 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v929<<(uint(int32(1))%32))), 8390192, 2))))
	v935 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v921)), 20, 4)))
	v936 = F___lctrans_impl(m, v932+int32(8388608), v935)
	mBase = m.M
	goto L230
L237:
	;
	v1245 = int32(100)
	goto L203
L238:
	;
	v1055 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v1055 == int32(0) {
		goto L242
	} else {
		goto L243
	}
L239:
	;
	goto L240
L240:
	;
	v1089 = F__ZnwmRKSt9nothrow_t(m, v1046, int32(16486836))
	mBase = m.M
	v1090 = m.ExcPending
	if v1090 != 0 {
		goto L1
	} else {
		goto L249
	}
L241:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 8, 4))) = int32(8842921)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 4, 4))) = v1077
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 0, 4))) = int32(0)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v853)
	mBase = m.M
	v1086 = m.ExcPending
	if v1086 != 0 {
		goto L1
	} else {
		goto L248
	}
L242:
	;
	v1059 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v1059
	v1062 = v1059
	goto L244
L243:
	;
	v1062 = v1055
	goto L244
L244:
	;
	goto L245
L245:
	;
	goto L247
L247:
	;
	v1073 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v1076 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1062)), 20, 4)))
	v1077 = F___lctrans_impl(m, v1073+int32(8388608), v1076)
	mBase = m.M
	goto L241
L248:
	;
	v1245 = int32(37)
	goto L203
L249:
	;
	v1092 = v897 << (uint(int32(2)) % 32)
	v1093 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1092+v1093)), 0, 4))) = v1089
	v1096 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v1098 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1096+v1092)), 0, 4)))
	if v1098 == int32(0) {
		goto L250
	} else {
		goto L251
	}
L250:
	;
	v1245 = int32(13)
	goto L203
L251:
	;
	goto L252
L252:
	;
	v1104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v1104 < int32(0) {
		goto L255
	} else {
		goto L256
	}
L253:
	;
	if int32(base.Ui32(v1113)>>(uint(int32(4))%32))&int32(1) != 0 {
		goto L204
	} else {
		goto L259
	}
L254:
	;
	goto L253
L255:
	;
	v1107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1113 = v1107
	goto L254
L256:
	;
	goto L257
L257:
	;
	v1108 = F___lockfile(m, v21)
	mBase = m.M
	v1109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v1108 == int32(0) {
		v1113 = v1109
		goto L254
	} else {
		goto L258
	}
L258:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v1113 = v1109
	goto L254
L259:
	;
	v1122 = v1046
	v1126 = v1098
	goto L260
L260:
	;
	v1134 = F_fgetc(m, v21)
	mBase = m.M
	v1135 = m.ExcPending
	if v1135 != 0 {
		goto L1
	} else {
		goto L264
	}
L261:
	;
	if v1122 != int32(1) {
		goto L204
	} else {
		goto L273
	}
L262:
	;
	goto L261
L263:
	;
	if v1122 == int32(0) {
		goto L204
	} else {
		goto L265
	}
L264:
	;
	switch v1134 + int32(1) {
	case 0:
		goto L204
	case 1:
		goto L262
	default:
		goto L263
	}
L265:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 1))) = uint8(v1134)
	v1141 = int32(1)
	v1147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v1147 < int32(0) {
		goto L268
	} else {
		goto L269
	}
L266:
	;
	if int32(base.Ui32(v1156)>>(uint(int32(4))%32))&int32(1) == int32(0) {
		v1122 = v1122 - v1141
		v1126 = v1126 + v1141
		goto L260
	} else {
		goto L272
	}
L267:
	;
	goto L266
L268:
	;
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1156 = v1150
	goto L267
L269:
	;
	goto L270
L270:
	;
	v1151 = F___lockfile(m, v21)
	mBase = m.M
	v1152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v1151 == int32(0) {
		v1156 = v1152
		goto L267
	} else {
		goto L271
	}
L271:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v1156 = v1152
	goto L267
L272:
	;
	goto L204
L273:
	;
	v1166 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1126)), 0, 1))) = uint8(v1166)
	v1172 = v897 + int32(1)
	v1173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	if base.Ui32(v1172) < base.Ui32(v1173) {
		v892 = v892 + int32(20)
		v897 = v1172
		goto L224
	} else {
		goto L274
	}
L274:
	;
	goto L225
L275:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L276:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L277:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 24, 4))) = int32(8847635)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 20, 4))) = v1229
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v853)), 16, 4))) = int32(28)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v853+int32(16))
	mBase = m.M
	v1240 = m.ExcPending
	if v1240 != 0 {
		goto L1
	} else {
		goto L284
	}
L278:
	;
	v1211 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v1211
	v1214 = v1211
	goto L280
L279:
	;
	v1214 = v1207
	goto L280
L280:
	;
	goto L281
L281:
	;
	goto L283
L283:
	;
	v1225 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v1228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1214)), 20, 4)))
	v1229 = F___lctrans_impl(m, v1225+int32(8388608), v1228)
	mBase = m.M
	goto L277
L284:
	;
	v1245 = int32(100)
	goto L203
L285:
	;
	v1260 = m.G0
	v1262 = v1260 - int32(1360)
	m.G0 = v1262
	v1268 = F_fread(m, v1262+int32(144), int32(1), int32(4), v21)
	mBase = m.M
	v1269 = m.ExcPending
	if v1269 != 0 {
		goto L1
	} else {
		goto L287
	}
L286:
	;
	m.G0 = v1262 + int32(1360)
	v2192 = v2104
	goto L16
L287:
	;
	if v1268 != int32(4) {
		goto L288
	} else {
		goto L289
	}
L288:
	;
	v1272 = m.G1
	v1273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1272)), 0, 4)))
	v1277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v1277 == int32(0) {
		goto L292
	} else {
		goto L293
	}
L289:
	;
	goto L290
L290:
	;
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 144, 4)))
	v1317 = int32(8)
	v1321 = int32(base.Ui32((v1311^base.I32_rotr(v1311, int32(16)))&int32(-16711936))>>(uint(v1317)%32)) ^ base.I32_rotr(v1311, v1317)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4))) = v1321
	if v1311 == int32(0) {
		goto L299
	} else {
		goto L300
	}
L291:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 136, 4))) = int32(8833832)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 132, 4))) = v1299
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 128, 4))) = v1273
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v1262+int32(128))
	mBase = m.M
	v1309 = m.ExcPending
	if v1309 != 0 {
		goto L1
	} else {
		goto L298
	}
L292:
	;
	v1281 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v1281
	v1284 = v1281
	goto L294
L293:
	;
	v1284 = v1277
	goto L294
L294:
	;
	v1286 = v1273 >> (uint(int32(31)) % 32)
	v1288 = v1273 ^ v1286 - v1286
	if base.Ui32(v1288) <= base.Ui32(int32(79)) {
		goto L295
	} else {
		goto L296
	}
L295:
	;
	v1292 = v1288
	goto L297
L296:
	;
	v1292 = int32(0)
	goto L297
L297:
	;
	v1295 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1292<<(uint(int32(1))%32))), 8390192, 2))))
	v1298 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1284)), 20, 4)))
	v1299 = F___lctrans_impl(m, v1295+int32(8388608), v1298)
	mBase = m.M
	goto L291
L298:
	;
	v2104 = int32(100)
	goto L286
L299:
	;
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, l1, int32(2), int32(1810), int32(8821052), int32(0))
	mBase = m.M
	v1330 = m.ExcPending
	if v1330 != 0 {
		goto L1
	} else {
		goto L302
	}
L300:
	;
	goto L301
L301:
	;
	if base.Ui32(int32(1025)) <= base.Ui32(v1321) {
		goto L303
	} else {
		goto L304
	}
L302:
	;
	v2104 = int32(37)
	goto L286
L303:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 0, 4))) = v1321
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, l1, int32(2), int32(1810), int32(8424749), v1262)
	mBase = m.M
	v1339 = m.ExcPending
	if v1339 != 0 {
		goto L1
	} else {
		goto L306
	}
L304:
	;
	goto L305
L305:
	;
	if v1311 != int32(262144) {
		goto L310
	} else {
		goto L311
	}
L306:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4))) = int32(0)
	v2104 = int32(37)
	goto L286
L307:
	;
	F__ZN2ib5errorD2Ev(m, v1436)
	mBase = m.M
	v2099 = m.ExcPending
	if v2099 != 0 {
		goto L1
	} else {
		goto L454
	}
L308:
	;
	v2056 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2056)), 0, 4))) = int32(28)
	v2063 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v2063 == int32(0) {
		goto L447
	} else {
		goto L448
	}
L309:
	;
	v1999 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1999)), 0, 4))) = int32(28)
	v2006 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v2006 == int32(0) {
		goto L439
	} else {
		goto L440
	}
L310:
	;
	v1346 = v1321 * int32(72)
	v1348 = F__ZnwmRKSt9nothrow_t(m, v1346, int32(16486836))
	mBase = m.M
	v1349 = m.ExcPending
	if v1349 != 0 {
		goto L1
	} else {
		goto L313
	}
L311:
	;
	goto L312
L312:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8813295), int32(8702013), int32(2620))
	mBase = m.M
	v1983 = m.ExcPending
	if v1983 != 0 {
		goto L1
	} else {
		goto L437
	}
L313:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 48, 4))) = v1348
	if v1348 == int32(0) {
		goto L314
	} else {
		goto L315
	}
L314:
	;
	v2104 = int32(13)
	goto L286
L315:
	;
	goto L316
L316:
	;
	if v1346 != 0 {
		goto L317
	} else {
		goto L318
	}
L317:
	;
	base.MemoryFill(m, v1348, int32(0), v1346)
	goto L319
L318:
	;
	goto L319
L319:
	;
	v1363 = v1348
	v1370 = v4
	goto L320
L320:
	;
	v1375 = F_fread(m, v1262+int32(1312), int32(1), int32(44), v21)
	mBase = m.M
	v1376 = m.ExcPending
	if v1376 != 0 {
		goto L1
	} else {
		goto L322
	}
L321:
	;
	v2104 = int32(0)
	goto L286
L322:
	;
	if v1375 != int32(44) {
		goto L323
	} else {
		goto L324
	}
L323:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 112, 4))) = int32(44)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 116, 4))) = v1375
	v1388 = F_snprintf(m, v1262+int32(288), int32(1024), int32(8483885), v1262+int32(112))
	mBase = m.M
	v1389 = m.ExcPending
	if v1389 != 0 {
		goto L1
	} else {
		goto L326
	}
L324:
	;
	goto L325
L325:
	;
	v1459 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1312, 8)))
	v1460 = int64(56)
	v1462 = int64(65280)
	v1464 = int64(40)
	v1467 = int64(16711680)
	v1469 = int64(24)
	v1471 = int64(4278190080)
	v1473 = int64(8)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 0, 8))) = v1459<<(uint(v1460)%64) | v1459&v1462<<(uint(v1464)%64) | (v1459&v1467<<(uint(v1469)%64) | v1459&v1471<<(uint(v1473)%64)) | (int64(base.Ui64(v1459)>>(uint(v1473)%64))&v1471 | int64(base.Ui64(v1459)>>(uint(v1469)%64))&v1467 | (int64(base.Ui64(v1459)>>(uint(v1464)%64))&v1462 | int64(base.Ui64(v1459)>>(uint(v1460)%64))))
	v1496 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1320, 4)))
	v1497 = int32(16)
	v1500 = int32(-16711936)
	v1502 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 12, 4))) = int32(base.Ui32((v1496^base.I32_rotr(v1496, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1496, v1502)
	v1508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1324, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 16, 4))) = int32(base.Ui32((v1508^base.I32_rotr(v1508, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1508, v1502)
	v1520 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1328, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 20, 4))) = int32(base.Ui32((v1520^base.I32_rotr(v1520, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1520, v1502)
	v1532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 24, 4))) = int32(base.Ui32((v1532^base.I32_rotr(v1532, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1532, v1502)
	v1544 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 28, 4))) = int32(base.Ui32((v1544^base.I32_rotr(v1544, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1544, v1502)
	v1556 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1340, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 32, 4))) = int32(base.Ui32((v1556^base.I32_rotr(v1556, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1556, v1502)
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1344, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 36, 4))) = int32(base.Ui32((v1568^base.I32_rotr(v1568, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1568, v1502)
	v1580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1348, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 40, 4))) = int32(base.Ui32((v1580^base.I32_rotr(v1580, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1580, v1502)
	v1592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1352, 4)))
	v1602 = int32(base.Ui32((v1592^base.I32_rotr(v1592, v1497))&v1500)>>(uint(v1502)%32)) ^ base.I32_rotr(v1592, v1502)
	if base.Ui32(v1602-int32(194)) <= base.Ui32(int32(-194)) {
		goto L342
	} else {
		goto L343
	}
L326:
	;
	v1390 = m.G1
	v1391 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1390)), 0, 4)))
	v1395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v1395 == int32(0) {
		goto L328
	} else {
		goto L329
	}
L327:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 100, 4))) = v1417
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 96, 4))) = v1391
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 104, 4))) = v1262 + int32(288)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v1262+int32(96))
	mBase = m.M
	v1428 = m.ExcPending
	if v1428 != 0 {
		goto L1
	} else {
		goto L334
	}
L328:
	;
	v1399 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v1399
	v1402 = v1399
	goto L330
L329:
	;
	v1402 = v1395
	goto L330
L330:
	;
	v1404 = v1391 >> (uint(int32(31)) % 32)
	v1406 = v1391 ^ v1404 - v1404
	if base.Ui32(v1406) <= base.Ui32(int32(79)) {
		goto L331
	} else {
		goto L332
	}
L331:
	;
	v1410 = v1406
	goto L333
L332:
	;
	v1410 = int32(0)
	goto L333
L333:
	;
	v1413 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1410<<(uint(int32(1))%32))), 8390192, 2))))
	v1416 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1402)), 20, 4)))
	v1417 = F___lctrans_impl(m, v1413+int32(8388608), v1416)
	mBase = m.M
	goto L327
L334:
	;
	v1430 = v1262 + int32(148)
	base.MemoryFill(m, v1430, int32(0), int32(140))
	v1436 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v1430)
	mBase = m.M
	v1437 = m.ExcPending
	if v1437 != 0 {
		goto L1
	} else {
		goto L335
	}
L335:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1356, 4))) = int32(8927195)
	goto L336
L336:
	;
	v1442 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1436, v1262+int32(1356))
	mBase = m.M
	v1443 = m.ExcPending
	if v1443 != 0 {
		goto L338
	} else {
		goto L339
	}
L338:
	;
	v1452 = int32(m.ExcTag)
	v1453 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v1262
	F__ZN2ib5errorD2Ev(m, v1436)
	mBase = m.M
	v1457 = m.ExcPending
	if v1457 != 0 {
		goto L1
	} else {
		goto L341
	}
L339:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 1356, 4))) = v1262 + int32(288)
	v1449 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v1442, v1262+int32(1356))
	mBase = m.M
	v1450 = m.ExcPending
	if v1450 != 0 {
		goto L338
	} else {
		goto L340
	}
L340:
	;
	goto L307
L341:
	;
	{
		m.ExcTag = uint32(v1452)
		m.ExcVals[0] = uint64(v1453)
		m.ExcPending = 1
	}
	goto L1
L342:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 16, 4))) = v1602
	F__Z7ib_errfP3THD14ib_log_level_tjPKcz(m, l1, int32(2), int32(1817), int32(8443676), v1262+int32(16))
	mBase = m.M
	v1614 = m.ExcPending
	if v1614 != 0 {
		goto L1
	} else {
		goto L345
	}
L343:
	;
	goto L344
L344:
	;
	v1617 = F__ZnwmRKSt9nothrow_t(m, v1602, int32(16486836))
	mBase = m.M
	v1618 = m.ExcPending
	if v1618 != 0 {
		goto L1
	} else {
		goto L346
	}
L345:
	;
	v2104 = int32(37)
	goto L286
L346:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 8, 4))) = v1617
	if v1617 == int32(0) {
		goto L347
	} else {
		goto L348
	}
L347:
	;
	v2104 = int32(13)
	goto L286
L348:
	;
	goto L349
L349:
	;
	v1625 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v1625 < int32(0) {
		goto L352
	} else {
		goto L353
	}
L350:
	;
	if int32(base.Ui32(v1634)>>(uint(int32(4))%32))&int32(1) != 0 {
		goto L308
	} else {
		goto L356
	}
L351:
	;
	goto L350
L352:
	;
	v1628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1634 = v1628
	goto L351
L353:
	;
	goto L354
L354:
	;
	v1629 = F___lockfile(m, v21)
	mBase = m.M
	v1630 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v1629 == int32(0) {
		v1634 = v1630
		goto L351
	} else {
		goto L355
	}
L355:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v1634 = v1630
	goto L351
L356:
	;
	v1643 = v1602
	v1646 = v1617
	goto L357
L357:
	;
	v1655 = F_fgetc(m, v21)
	mBase = m.M
	v1656 = m.ExcPending
	if v1656 != 0 {
		goto L1
	} else {
		goto L361
	}
L358:
	;
	if v1643 != int32(1) {
		goto L308
	} else {
		goto L370
	}
L359:
	;
	goto L358
L360:
	;
	if v1643 == int32(0) {
		goto L308
	} else {
		goto L362
	}
L361:
	;
	switch v1655 + int32(1) {
	case 0:
		goto L308
	case 1:
		goto L359
	default:
		goto L360
	}
L362:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 0, 1))) = uint8(v1655)
	v1662 = int32(1)
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v1668 < int32(0) {
		goto L365
	} else {
		goto L366
	}
L363:
	;
	if int32(base.Ui32(v1677)>>(uint(int32(4))%32))&int32(1) == int32(0) {
		v1643 = v1643 - v1662
		v1646 = v1646 + v1662
		goto L357
	} else {
		goto L369
	}
L364:
	;
	goto L363
L365:
	;
	v1671 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1677 = v1671
	goto L364
L366:
	;
	goto L367
L367:
	;
	v1672 = F___lockfile(m, v21)
	mBase = m.M
	v1673 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v1672 == int32(0) {
		v1677 = v1673
		goto L364
	} else {
		goto L368
	}
L368:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v1677 = v1673
	goto L364
L369:
	;
	goto L308
L370:
	;
	v1687 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1646)), 0, 1))) = uint8(v1687)
	v1690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 40, 4)))
	v1693 = base.I64_extend_i32_u(v1690) * int64(12)
	v1694 = base.I32_wrap_i64(v1693)
	if base.I32_wrap_i64(int64(base.Ui64(v1693)>>(uint(int64(32))%64))) != 0 {
		goto L371
	} else {
		goto L372
	}
L371:
	;
	v1698 = int32(-1)
	goto L373
L372:
	;
	v1698 = v1694
	goto L373
L373:
	;
	v1700 = F__ZnwmRKSt9nothrow_t(m, v1698, int32(16486836))
	mBase = m.M
	v1701 = m.ExcPending
	if v1701 != 0 {
		goto L1
	} else {
		goto L374
	}
L374:
	;
	if v1700 == int32(0) {
		goto L375
	} else {
		goto L376
	}
L375:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 44, 4))) = int32(0)
	v2104 = int32(13)
	goto L286
L376:
	;
	goto L377
L377:
	;
	if v1690 == int32(0) {
		goto L379
	} else {
		goto L380
	}
L378:
	;
	v1976 = v1370 + int32(1)
	v1977 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 44, 4)))
	if base.Ui32(v1976) < base.Ui32(v1977) {
		v1363 = v1363 + int32(72)
		v1370 = v1976
		goto L320
	} else {
		goto L436
	}
L379:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 44, 4))) = v1700
	goto L378
L380:
	;
	goto L381
L381:
	;
	v1711 = int32(12)
	v1714 = base.I32_rem_u_s(v1694-v1711, v1711)
	v1715 = v1694 - v1714
	if v1715 != 0 {
		goto L382
	} else {
		goto L383
	}
L382:
	;
	base.MemoryFill(m, v1700, int32(0), v1715)
	goto L384
L383:
	;
	goto L384
L384:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1363)), 44, 4))) = v1700
	v1722 = v1700
	v1731 = int32(0)
	goto L385
L385:
	;
	v1738 = F_fread(m, v1262+int32(288), int32(1), int32(12), v21)
	mBase = m.M
	v1739 = m.ExcPending
	if v1739 != 0 {
		goto L1
	} else {
		goto L387
	}
L386:
	;
	goto L378
L387:
	;
	if v1738 != int32(12) {
		goto L388
	} else {
		goto L389
	}
L388:
	;
	v1742 = m.G1
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1742)), 0, 4)))
	v1747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v1747 == int32(0) {
		goto L392
	} else {
		goto L393
	}
L389:
	;
	goto L390
L390:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 8, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 0, 8))) = int64(0)
	v1785 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 292, 4)))
	v1786 = int32(8)
	v1787 = base.I32_rotr(v1785, v1786)
	v1792 = int32(16)
	v1805 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 288, 4)))
	v1807 = v1805 & int32(-15794176)
	v1811 = int32(-16711936)
	v1818 = int32(base.Ui32(v1787)>>(uint(int32(9))%32))&int32(4194304) | (int32(base.Ui32((v1785^int32(base.Ui32(v1785)>>(uint(v1792)%32)))&int32(65280))>>(uint(v1786)%32))^v1787)&int32(1023)<<(uint(int32(12))%32) | (int32(base.Ui32((v1807|base.I32_rotr(v1807, v1792))&v1811)>>(uint(v1786)%32)) ^ base.I32_rotr(v1807, v1786))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 8, 2))) = uint16(v1818)
	v1823 = int32(base.Ui32(v1818) >> (uint(v1792) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722+int32(10))), 0, 1))) = uint8(v1823)
	v1825 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 296, 4)))
	v1835 = int32(base.Ui32((v1825^base.I32_rotr(v1825, v1792))&v1811)>>(uint(v1786)%32)) ^ base.I32_rotr(v1825, v1786)
	if base.Ui32(v1835-int32(194)) <= base.Ui32(int32(-194)) {
		goto L399
	} else {
		goto L400
	}
L391:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 88, 4))) = int32(8834690)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 84, 4))) = v1769
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 80, 4))) = v1743
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v1262+int32(80))
	mBase = m.M
	v1779 = m.ExcPending
	if v1779 != 0 {
		goto L1
	} else {
		goto L398
	}
L392:
	;
	v1751 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v1751
	v1754 = v1751
	goto L394
L393:
	;
	v1754 = v1747
	goto L394
L394:
	;
	v1756 = v1743 >> (uint(int32(31)) % 32)
	v1758 = v1743 ^ v1756 - v1756
	if base.Ui32(v1758) <= base.Ui32(int32(79)) {
		goto L395
	} else {
		goto L396
	}
L395:
	;
	v1762 = v1758
	goto L397
L396:
	;
	v1762 = int32(0)
	goto L397
L397:
	;
	v1765 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1762<<(uint(int32(1))%32))), 8390192, 2))))
	v1768 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1754)), 20, 4)))
	v1769 = F___lctrans_impl(m, v1765+int32(8388608), v1768)
	mBase = m.M
	goto L391
L398:
	;
	v2104 = int32(100)
	goto L286
L399:
	;
	v1844 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4)))
	if v1844 == int32(0) {
		goto L403
	} else {
		goto L404
	}
L400:
	;
	goto L401
L401:
	;
	v1880 = F__ZnwmRKSt9nothrow_t(m, v1835, int32(16486836))
	mBase = m.M
	v1881 = m.ExcPending
	if v1881 != 0 {
		goto L1
	} else {
		goto L410
	}
L402:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 56, 4))) = int32(8843041)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 52, 4))) = v1866
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 48, 4))) = int32(0)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v1262+int32(48))
	mBase = m.M
	v1877 = m.ExcPending
	if v1877 != 0 {
		goto L1
	} else {
		goto L409
	}
L403:
	;
	v1848 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v1848
	v1851 = v1848
	goto L405
L404:
	;
	v1851 = v1844
	goto L405
L405:
	;
	goto L406
L406:
	;
	goto L408
L408:
	;
	v1862 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v1865 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1851)), 20, 4)))
	v1866 = F___lctrans_impl(m, v1862+int32(8388608), v1865)
	mBase = m.M
	goto L402
L409:
	;
	v2104 = int32(37)
	goto L286
L410:
	;
	if v1880 == int32(0) {
		goto L411
	} else {
		goto L412
	}
L411:
	;
	v2104 = int32(13)
	goto L286
L412:
	;
	goto L413
L413:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1722)), 4, 4))) = v1880
	v1888 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v1888 < int32(0) {
		goto L416
	} else {
		goto L417
	}
L414:
	;
	if int32(base.Ui32(v1897)>>(uint(int32(4))%32))&int32(1) != 0 {
		goto L309
	} else {
		goto L420
	}
L415:
	;
	goto L414
L416:
	;
	v1891 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1897 = v1891
	goto L415
L417:
	;
	goto L418
L418:
	;
	v1892 = F___lockfile(m, v21)
	mBase = m.M
	v1893 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v1892 == int32(0) {
		v1897 = v1893
		goto L415
	} else {
		goto L419
	}
L419:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v1897 = v1893
	goto L415
L420:
	;
	v1909 = v1835
	v1913 = v1880
	goto L421
L421:
	;
	v1918 = F_fgetc(m, v21)
	mBase = m.M
	v1919 = m.ExcPending
	if v1919 != 0 {
		goto L1
	} else {
		goto L425
	}
L422:
	;
	if v1909 != int32(1) {
		goto L309
	} else {
		goto L434
	}
L423:
	;
	goto L422
L424:
	;
	if v1909 == int32(0) {
		goto L309
	} else {
		goto L426
	}
L425:
	;
	switch v1918 + int32(1) {
	case 0:
		goto L309
	case 1:
		goto L423
	default:
		goto L424
	}
L426:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1913)), 0, 1))) = uint8(v1918)
	v1925 = int32(1)
	v1931 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 72, 4)))
	if v1931 < int32(0) {
		goto L429
	} else {
		goto L430
	}
L427:
	;
	if int32(base.Ui32(v1940)>>(uint(int32(4))%32))&int32(1) == int32(0) {
		v1909 = v1909 - v1925
		v1913 = v1913 + v1925
		goto L421
	} else {
		goto L433
	}
L428:
	;
	goto L427
L429:
	;
	v1934 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	v1940 = v1934
	goto L428
L430:
	;
	goto L431
L431:
	;
	v1935 = F___lockfile(m, v21)
	mBase = m.M
	v1936 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4)))
	if v1935 == int32(0) {
		v1940 = v1936
		goto L428
	} else {
		goto L432
	}
L432:
	;
	F___unlockfile(m, v21)
	mBase = m.M
	v1940 = v1936
	goto L428
L433:
	;
	goto L309
L434:
	;
	v1950 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1913)), 0, 1))) = uint8(v1950)
	v1955 = v1731 + int32(1)
	if v1955 != v1690 {
		v1722 = v1722 + int32(12)
		v1731 = v1955
		goto L385
	} else {
		goto L435
	}
L435:
	;
	goto L386
L436:
	;
	goto L321
L437:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L438:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 72, 4))) = int32(8847845)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 68, 4))) = v2028
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 64, 4))) = int32(28)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v1262-int32(-64))
	mBase = m.M
	v2039 = m.ExcPending
	if v2039 != 0 {
		goto L1
	} else {
		goto L445
	}
L439:
	;
	v2010 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v2010
	v2013 = v2010
	goto L441
L440:
	;
	v2013 = v2006
	goto L441
L441:
	;
	goto L442
L442:
	;
	goto L444
L444:
	;
	v2024 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v2027 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2013)), 20, 4)))
	v2028 = F___lctrans_impl(m, v2024+int32(8388608), v2027)
	mBase = m.M
	goto L438
L445:
	;
	v2104 = int32(100)
	goto L286
L446:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 40, 4))) = int32(8847582)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 36, 4))) = v2085
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1262)), 32, 4))) = int32(28)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v1262+int32(32))
	mBase = m.M
	v2096 = m.ExcPending
	if v2096 != 0 {
		goto L1
	} else {
		goto L453
	}
L447:
	;
	v2067 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v2067
	v2070 = v2067
	goto L449
L448:
	;
	v2070 = v2063
	goto L449
L449:
	;
	goto L450
L450:
	;
	goto L452
L452:
	;
	v2081 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v2084 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2070)), 20, 4)))
	v2085 = F___lctrans_impl(m, v2081+int32(8388608), v2084)
	mBase = m.M
	goto L446
L453:
	;
	v2104 = int32(100)
	goto L286
L454:
	;
	v2104 = int32(100)
	goto L286
L455:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 56, 4))) = int32(8847346)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 52, 4))) = v2179
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 48, 4))) = int32(28)
	F__Z11ib_senderrfP3THD14ib_log_level_tjz(m, l1, int32(2), int32(1810), v18+int32(48))
	mBase = m.M
	v2190 = m.ExcPending
	if v2190 != 0 {
		goto L1
	} else {
		goto L462
	}
L456:
	;
	v2161 = int32(18769992)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770016, 0, 4))) = v2161
	v2164 = v2161
	goto L458
L457:
	;
	v2164 = v2157
	goto L458
L458:
	;
	goto L459
L459:
	;
	goto L461
L461:
	;
	v2175 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, 56, 8390192, 2))))
	v2178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2164)), 20, 4)))
	v2179 = F___lctrans_impl(m, v2175+int32(8388608), v2178)
	mBase = m.M
	goto L455
L462:
	;
	v2192 = int32(100)
	goto L16
L463:
	;
	v2209 = v2192
	goto L3
}
func F__ZL28row_purge_remove_sec_if_possP12purge_node_tP12dict_index_tPK8dtuple_t(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int64
	_ = v5
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int64
	_ = v41
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v53 int32
	_ = v53
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v133 int32
	_ = v133
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v152 int32
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int64
	_ = v166
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v173 int32
	_ = v173
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v192 int32
	_ = v192
	var v193 int32
	_ = v193
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int64
	_ = v199
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v204 int64
	_ = v204
	var v207 int64
	_ = v207
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v213 int64
	_ = v213
	var v234 int64
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v240 int32
	_ = v240
	var v247 int32
	_ = v247
	var v253 int32
	_ = v253
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v272 int32
	_ = v272
	var v284 int32
	_ = v284
	var v291 int32
	_ = v291
	var v303 int32
	_ = v303
	var v308 int32
	_ = v308
	var v314 int32
	_ = v314
	var v316 int32
	_ = v316
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v335 int32
	_ = v335
	var v338 int32
	_ = v338
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v351 int32
	_ = v351
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v363 int32
	_ = v363
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v388 int32
	_ = v388
	var v393 int32
	_ = v393
	var v395 int64
	_ = v395
	var v398 int32
	_ = v398
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v407 int64
	_ = v407
	var v413 int64
	_ = v413
	var v415 int32
	_ = v415
	var v421 int64
	_ = v421
	var v422 int32
	_ = v422
	var v426 int32
	_ = v426
	var v430 int32
	_ = v430
	var v433 int64
	_ = v433
	var v435 int32
	_ = v435
	var v440 int32
	_ = v440
	var v447 int32
	_ = v447
	var v448 int64
	_ = v448
	var v452 int32
	_ = v452
	var v455 int32
	_ = v455
	var v459 int32
	_ = v459
	var v461 int32
	_ = v461
	var v472 int32
	_ = v472
	var v475 int64
	_ = v475
	var v477 int32
	_ = v477
	var v479, v479__h uint64
	_, _ = v479, v479__h
	var v497 int32
	_ = v497
	var v512 int32
	_ = v512
	var v515 int32
	_ = v515
	var v520 int32
	_ = v520
	var v521 int32
	_ = v521
	var v538 int32
	_ = v538
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v547 int32
	_ = v547
	var v549 int32
	_ = v549
	var v550 int32
	_ = v550
	var v551 int32
	_ = v551
	var v554 int32
	_ = v554
	var v561 int32
	_ = v561
	var v562 int32
	_ = v562
	var v569 int32
	_ = v569
	var v570 int32
	_ = v570
	var v572 int32
	_ = v572
	var v573 int32
	_ = v573
	var v574 int64
	_ = v574
	var v575 int64
	_ = v575
	var v577 int64
	_ = v577
	var v579 int64
	_ = v579
	var v582 int64
	_ = v582
	var v584 int64
	_ = v584
	var v586 int64
	_ = v586
	var v588 int64
	_ = v588
	var v611 int32
	_ = v611
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v615 int32
	_ = v615
	var v616 int32
	_ = v616
	var v622 int32
	_ = v622
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v639 int32
	_ = v639
	var v640 int32
	_ = v640
	var v642 int32
	_ = v642
	var v650 int32
	_ = v650
	var v651 int32
	_ = v651
	var v655 int32
	_ = v655
	var v659 int32
	_ = v659
	var v662 int64
	_ = v662
	var v664 int32
	_ = v664
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v681 int32
	_ = v681
	var v683 int32
	_ = v683
	var v690 int32
	_ = v690
	var v694 int32
	_ = v694
	var v695 int64
	_ = v695
	var v699 int32
	_ = v699
	var v702 int32
	_ = v702
	var v709 int32
	_ = v709
	var v711 int32
	_ = v711
	var v713 int64
	_ = v713
	var v717 int64
	_ = v717
	var v721 int64
	_ = v721
	var v723 int32
	_ = v723
	var v729 int32
	_ = v729
	var v730 int32
	_ = v730
	var v734 int32
	_ = v734
	var v737 int32
	_ = v737
	var v752 int32
	_ = v752
	v5 = int64(0)
	v13 = m.G0
	v15 = v13 - int32(832)
	m.G0 = v15
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v15 + int32(832)
	return
L2:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v20 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 688, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = v20
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v19
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v15 + int32(32)
	v34 = v15 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = v34
	v37 = v15 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 168, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4))) = v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v34
	goto L3
L3:
	;
	v41 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8))) = v41
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v15, int32(744), v43, v43__h)
	base.Simd_p_v128_store(m, v15, int32(728), v43, v43__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 776, 8))) = v41
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 8))) = int64(34359738368)
	v53 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 784, 4))) = v53
	base.Simd_p_v128_store(m, v15, int32(792), v43, v43__h)
	base.Simd_p_v128_store(m, v15, int32(808), v43, v43__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 824, 4))) = v53
	F__Z14log_free_checkv(m)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return
L5:
	;
	goto L7
L6:
	;
	F__ZN5mtr_tD2Ev(m, v15)
	mBase = m.M
	v455 = m.ExcPending
	if v455 != 0 {
		goto L4
	} else {
		goto L114
	}
L7:
	;
	v65 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 688, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = v65
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 2))) = uint16(v65)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v65
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v65
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 712, 4))) = v65
	v82 = v15 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = v82
	v85 = v15 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 168, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4))) = v85
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v82
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))))
	v91 = v89 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))) = uint8(v91)
	goto L10
L8:
	;
	goto L6
L9:
	;
	v447 = int32(m.ExcTag)
	v448 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN5mtr_tD2Ev(m, v15)
	mBase = m.M
	v452 = m.ExcPending
	if v452 != 0 {
		goto L4
	} else {
		goto L113
	}
L10:
	;
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v93)), 28, 4)))
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 32, 4)))
	if v95 != 0 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v94
	goto L13
L12:
	;
	goto L13
L13:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = l1
	v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v98&int32(16) != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	v422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 820, 4)))
	if v422 == int32(0) {
		goto L108
	} else {
		goto L109
	}
L15:
	;
	F__ZN5mtr_t6commitEv(m, v15)
	mBase = m.M
	v415 = m.ExcPending
	if v415 != 0 {
		goto L9
	} else {
		goto L106
	}
L16:
	;
	v132 = F__ZL18row_purge_poss_secP12purge_node_tP12dict_index_tPK8dtuple_tP5mtr_t(m, l0, l1, l2, v15)
	mBase = m.M
	v133 = m.ExcPending
	if v133 != 0 {
		goto L9
	} else {
		goto L26
	}
L17:
	;
	v105 = F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m, l2, int32(2), v15+int32(728), int32(0), v15)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L9
	} else {
		goto L20
	}
L18:
	;
	goto L19
L19:
	;
	v109 = int32(2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 772, 4))) = v109
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 816, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 808, 8))) = int64(17179869187)
	v119 = F__ZN9btr_cur_t11search_leafEPK8dtuple_t15page_cur_mode_t14btr_latch_modeP5mtr_t(m, v15+int32(728), l2, int32(4), v109, v15)
	mBase = m.M
	v120 = m.ExcPending
	if v120 != 0 {
		goto L9
	} else {
		goto L22
	}
L20:
	;
	if v105 == int32(0) {
		goto L16
	} else {
		goto L21
	}
L21:
	;
	v413 = v5
	goto L15
L22:
	;
	if v119 != 0 {
		v413 = v5
		goto L15
	} else {
		goto L23
	}
L23:
	;
	v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 2))))
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	switch v121&(v123-int32(1)) - int32(99) {
	case 0, 2:
		v413 = v5
		goto L15
	default:
		goto L24
	}
L24:
	;
	v129 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 756, 2))))
	v130 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	if v129 != v130 {
		v413 = v5
		goto L15
	} else {
		goto L25
	}
L25:
	;
	goto L16
L26:
	;
	if v132 == int32(0) {
		v413 = v5
		goto L15
	} else {
		goto L27
	}
L27:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137)), 36, 4)))
	v144 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136+v138&int32(1)-int32(6))), 0, 1))))
	if v144&int32(32) == int32(0) {
		goto L28
	} else {
		goto L29
	}
L28:
	;
	F__ZL24row_purge_del_mark_errorRK9btr_cur_tRK8dtuple_t(m, v15+int32(728), l2)
	mBase = m.M
	v152 = m.ExcPending
	if v152 != 0 {
		goto L9
	} else {
		goto L31
	}
L29:
	;
	goto L30
L30:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v159&int32(16) == int32(0) {
		goto L34
	} else {
		goto L35
	}
L31:
	;
	F__ZN5mtr_t6commitEv(m, v15)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L9
	} else {
		goto L32
	}
L32:
	;
	v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	F__Z18dict_set_corruptedP5trx_tP12dict_index_tPKc(m, v155, l1, int32(8651794))
	mBase = m.M
	v158 = m.ExcPending
	if v158 != 0 {
		goto L9
	} else {
		goto L33
	}
L33:
	;
	v421 = v5
	goto L14
L34:
	;
	v192 = F__Z25btr_cur_optimistic_deleteP9btr_cur_tmP5mtr_t(m, v15+int32(728), int32(0), v15)
	mBase = m.M
	v193 = m.ExcPending
	if v193 != 0 {
		goto L9
	} else {
		goto L40
	}
L35:
	;
	v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 740, 4)))
	v166 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 0, 8)))
	if v164 == base.I32_wrap_i64(v166) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165)), 168, 4)))
	v172 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+int32(54))), 0, 2))))
	v173 = int32(8)
	if base.Ui32(int32(1)) < base.Ui32((v172<<(uint(v173)%32)|int32(base.Ui32(v172)>>(uint(v173)%32)))&int32(65535)) {
		goto L34
	} else {
		goto L37
	}
L37:
	;
	v183 = F__Z24lock_test_prdt_page_lockPK5trx_t9page_id_t(m, int32(0), v166)
	mBase = m.M
	v184 = m.ExcPending
	if v184 != 0 {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	if v183 == int32(0) {
		v413 = v5
		goto L15
	} else {
		goto L39
	}
L39:
	;
	goto L34
L40:
	;
	if v192 != int32(1000) {
		v413 = v5
		goto L15
	} else {
		goto L41
	}
L41:
	;
	v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 740, 4)))
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197)), 168, 4)))
	v199 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 56, 8)))
	v200 = int64(56)
	v202 = int64(65280)
	v204 = int64(40)
	v207 = int64(16711680)
	v209 = int64(24)
	v211 = int64(4278190080)
	v213 = int64(8)
	v234 = v199<<(uint(v200)%64) | v199&v202<<(uint(v204)%64) | (v199&v207<<(uint(v209)%64) | v199&v211<<(uint(v213)%64)) | (int64(base.Ui64(v199)>>(uint(v213)%64))&v211 | int64(base.Ui64(v199)>>(uint(v209)%64))&v207 | (int64(base.Ui64(v199)>>(uint(v204)%64))&v202 | int64(base.Ui64(v199)>>(uint(v200)%64))))
	goto L42
L42:
	;
	v237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27585052, 0, 4)))
	v238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v237)), 40, 4)))
	v240 = v238 + int32(88)
	v247 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 1))))
	if v247&int32(15) == int32(0) {
		goto L46
	} else {
		goto L47
	}
L43:
	;
	if v388 != 0 {
		goto L92
	} else {
		goto L93
	}
L45:
	;
	goto L43
L46:
	;
	v253 = int32(10)
	v255 = base.AtomicRmwCmpxchg32(m, v240, int32(4), int32(0), v253)
	v388 = v255 & v253
	goto L45
L47:
	;
	goto L48
L48:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 0, 4)))
	v259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 4, 4)))
	v261 = v259 & int32(1073741823)
	v262 = m.G1
	v265 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262+int32(4))), 0, 4)))
	v266 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 20, 4)))
	if v261 != v266 {
		goto L53
	} else {
		goto L54
	}
L49:
	;
	v388 = v381
	goto L45
L50:
	;
	v381 = v375
	goto L49
L51:
	;
	v351 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 72, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 16, 4))) = v351
	v354 = v265 + int32(72)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 12, 4))) = v354
	v357 = v238 + int32(104)
	if v351 != v354 {
		goto L88
	} else {
		goto L89
	}
L52:
	;
	v338 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	if v338 == int32(0) {
		v348 = v335
		goto L51
	} else {
		goto L84
	}
L53:
	;
	v291 = int32(56)
	if v261 == int32(1073741822) {
		v375 = v291
		goto L50
	} else {
		goto L60
	}
L54:
	;
	if v258&int32(8) == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	if v258&int32(3) != int32(1) {
		goto L53
	} else {
		goto L58
	}
L56:
	;
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	if int32(0) <= v272 {
		goto L55
	} else {
		goto L57
	}
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4))) = int32(0)
	v335 = v259 & int32(1073741824)
	goto L52
L58:
	;
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4)))
	if base.Ui32(int32(2147483646)) < base.Ui32(v284) {
		v375 = int32(6)
		goto L50
	} else {
		goto L59
	}
L59:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4))) = v284 + int32(1)
	v381 = int32(0)
	goto L49
L60:
	;
	if v261 == int32(0) {
		goto L62
	} else {
		goto L63
	}
L61:
	;
	if v258&int32(128) != 0 {
		goto L67
	} else {
		goto L68
	}
L62:
	;
	if v259 == int32(0) {
		goto L61
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	v381 = int32(10)
	goto L49
L65:
	;
	if v258&int32(4) != 0 {
		goto L61
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 76, 4)))
	if v303 == int32(0) {
		goto L70
	} else {
		goto L71
	}
L68:
	;
	v316 = v266
	goto L69
L69:
	;
	v321 = base.AtomicRmwCmpxchg32(m, v240, int32(4), v259, v316|v259&int32(1073741824))
	if v259 != v321 {
		goto L76
	} else {
		goto L77
	}
L70:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 76, 4))) = int32(-12)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4))) = v238 + int32(104)
	if v308 != 0 {
		goto L73
	} else {
		goto L74
	}
L73:
	;
	v314 = v266 | int32(-2147483648)
	goto L75
L74:
	;
	v314 = v266
	goto L75
L75:
	;
	v316 = v314
	goto L69
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4))) = int32(0)
	v325 = int32(12)
	if v258&v325 == v325 {
		goto L79
	} else {
		goto L80
	}
L77:
	;
	goto L78
L78:
	;
	if v258&int32(8) == int32(0) {
		v348 = v259
		goto L51
	} else {
		goto L83
	}
L79:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 8, 4)))
	if v329 != 0 {
		v375 = v291
		goto L50
	} else {
		goto L82
	}
L80:
	;
	goto L81
L81:
	;
	v381 = int32(10)
	goto L49
L82:
	;
	goto L81
L83:
	;
	v335 = v259
	goto L52
L84:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4))) = int32(0)
	if v258&int32(4) != 0 {
		goto L85
	} else {
		goto L86
	}
L85:
	;
	v347 = int32(56)
	goto L87
L86:
	;
	v347 = int32(10)
	goto L87
L87:
	;
	v381 = v347
	goto L49
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v351-int32(4))), 0, 4))) = v357
	goto L90
L89:
	;
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 72, 4))) = v357
	v363 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v265)), 80, 4))) = v363
	if v348 == v363 {
		v375 = v363
		goto L50
	} else {
		goto L91
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v240)), 20, 4))) = int32(0)
	v375 = int32(62)
	goto L50
L92:
	;
	F__ZN21pthread_mutex_wrapperILb1EE7wr_waitEv(m, v240)
	mBase = m.M
	v393 = m.ExcPending
	if v393 != 0 {
		goto L9
	} else {
		goto L95
	}
L93:
	;
	goto L94
L94:
	;
	v395 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 80, 8)))
	if base.Ui64(v234) <= base.Ui64(v395) {
		v402 = int32(0)
		goto L96
	} else {
		goto L97
	}
L95:
	;
	goto L94
L96:
	;
	goto L100
L97:
	;
	v398 = F__ZN9trx_sys_t22find_same_or_older_lowEP5trx_ty(m, v238, v234)
	mBase = m.M
	v399 = m.ExcPending
	if v399 != 0 {
		goto L9
	} else {
		goto L98
	}
L98:
	;
	if v398 != 0 {
		v402 = int32(1)
		goto L96
	} else {
		goto L99
	}
L99:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v238)), 80, 8))) = v234
	v402 = int32(0)
	goto L96
L100:
	;
	v403 = F___pthread_mutex_unlock(m, v240)
	mBase = m.M
	goto L101
L101:
	;
	if v402 != 0 {
		goto L103
	} else {
		goto L104
	}
L103:
	;
	v407 = int64(1)
	goto L105
L104:
	;
	v407 = v234
	goto L105
L105:
	;
	v413 = v407
	goto L15
L106:
	;
	v421 = v413
	goto L14
L107:
	;
	v435 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 4)))
	if v435 == int32(0) {
		goto L6
	} else {
		goto L111
	}
L108:
	;
	F_dlfree(m, v422)
	mBase = m.M
	goto L107
L109:
	;
	v426 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v426 == int32(0) {
		goto L108
	} else {
		goto L110
	}
L110:
	;
	v430 = F_malloc_usable_size(m, v422)
	mBase = m.M
	v433 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v430))
	goto L108
L111:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v435, int32(1))
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L9
	} else {
		goto L112
	}
L112:
	;
	goto L8
L113:
	;
	{
		m.ExcTag = uint32(v447)
		m.ExcVals[0] = uint64(v448)
		m.ExcPending = 1
	}
	goto L4
L114:
	;
	if v421 == int64(0) {
		goto L1
	} else {
		goto L115
	}
L115:
	;
	v459 = v15 + int32(792)
	v461 = v15 + int32(776)
	v472 = int32(100)
	goto L117
L116:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L117:
	;
	v475 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 0, 8))) = v475
	v477 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v461)), 8, 4))) = v477
	v479, v479__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v459, v477, v479, v479__h)
	base.Simd_p_v128_store(m, v459, int32(16), v479, v479__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v459)), 32, 4))) = v477
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 760, 8))) = v475
	base.Simd_p_v128_store(m, v15, int32(744), v479, v479__h)
	base.Simd_p_v128_store(m, v15, int32(728), v479, v479__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 8))) = int64(34359738368)
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 688, 4))) = v477
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = v477
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 12, 4))) = v497
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 704, 8))) = v475
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = v15 + int32(32)
	v512 = v15 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = v512
	v515 = v15 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 168, 4))) = v515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4))) = v515
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v512
	goto L119
L118:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8494178), int32(8705179), int32(994))
	mBase = m.M
	v752 = m.ExcPending
	if v752 != 0 {
		goto L4
	} else {
		goto L176
	}
L119:
	;
	F__Z14log_free_checkv(m)
	mBase = m.M
	v520 = m.ExcPending
	if v520 != 0 {
		goto L4
	} else {
		goto L120
	}
L120:
	;
	goto L122
L121:
	;
	v702 = v472 - int32(1)
	if v702 != 0 {
		goto L163
	} else {
		goto L164
	}
L122:
	;
	v521 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 688, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 160, 4))) = v521
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 2))) = uint16(v521)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v521
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v521
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 712, 4))) = v521
	v538 = v15 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 176, 4))) = v538
	v541 = v15 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 168, 4))) = v541
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 164, 4))) = v541
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 172, 4))) = v538
	v545 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))))
	v547 = v545 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 6, 1))) = uint8(v547)
	goto L125
L124:
	;
	v694 = int32(m.ExcTag)
	v695 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v15
	F__ZN5mtr_tD2Ev(m, v15)
	mBase = m.M
	v699 = m.ExcPending
	if v699 != 0 {
		goto L4
	} else {
		goto L162
	}
L125:
	;
	v549 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v550 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v549)), 28, 4)))
	v551 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v550)), 32, 4)))
	if v551 != 0 {
		goto L126
	} else {
		goto L127
	}
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = v550
	goto L128
L127:
	;
	goto L128
L128:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 728, 4))) = l1
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 25, 1))))
	if v554&int32(16) != 0 {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(0), int32(8705179), int32(856))
	mBase = m.M
	v690 = m.ExcPending
	if v690 != 0 {
		goto L124
	} else {
		goto L161
	}
L130:
	;
	v651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 820, 4)))
	if v651 == int32(0) {
		goto L151
	} else {
		goto L152
	}
L131:
	;
	v572 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 740, 4)))
	v573 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v572)), 168, 4)))
	v574 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v573)), 56, 8)))
	v575 = int64(56)
	v577 = int64(65280)
	v579 = int64(40)
	v582 = int64(16711680)
	v584 = int64(24)
	v586 = int64(4278190080)
	v588 = int64(8)
	if v421 == v574<<(uint(v575)%64)|v574&v577<<(uint(v579)%64)|(v574&v582<<(uint(v584)%64)|v574&v586<<(uint(v588)%64))|(int64(base.Ui64(v574)>>(uint(v588)%64))&v586|int64(base.Ui64(v574)>>(uint(v584)%64))&v582|(int64(base.Ui64(v574)>>(uint(v579)%64))&v577|int64(base.Ui64(v574)>>(uint(v575)%64)))) {
		goto L139
	} else {
		goto L140
	}
L132:
	;
	v561 = F__Z10rtr_searchPK8dtuple_t14btr_latch_modeP10btr_pcur_tP9que_thr_tP5mtr_t(m, l2, int32(42), v15+int32(728), int32(0), v15)
	mBase = m.M
	v562 = m.ExcPending
	if v562 != 0 {
		goto L124
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	v569 = F__Z22row_search_index_entryPK8dtuple_t14btr_latch_modeP10btr_pcur_tP5mtr_t(m, l2, int32(42), v15+int32(728), v15)
	mBase = m.M
	v570 = m.ExcPending
	if v570 != 0 {
		goto L124
	} else {
		goto L137
	}
L135:
	;
	if v561 == int32(0) {
		goto L131
	} else {
		goto L136
	}
L136:
	;
	v650 = int32(1)
	goto L130
L137:
	;
	if v569 != 0 {
		goto L131
	} else {
		goto L138
	}
L138:
	;
	v650 = int32(1)
	goto L130
L139:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4)))
	v615 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v616 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v615)), 36, 4)))
	v622 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v614+v616&int32(1)-int32(6))), 0, 1))))
	if v622&int32(32) == int32(0) {
		goto L143
	} else {
		goto L144
	}
L140:
	;
	v611 = F__ZL18row_purge_poss_secP12purge_node_tP12dict_index_tPK8dtuple_tP5mtr_t(m, l0, l1, l2, v15)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L124
	} else {
		goto L141
	}
L141:
	;
	if v611 != 0 {
		goto L139
	} else {
		goto L142
	}
L142:
	;
	v650 = int32(1)
	goto L130
L143:
	;
	F__ZL24row_purge_del_mark_errorRK9btr_cur_tRK8dtuple_t(m, v15+int32(728), l2)
	mBase = m.M
	v630 = m.ExcPending
	if v630 != 0 {
		goto L124
	} else {
		goto L146
	}
L144:
	;
	goto L145
L145:
	;
	v634 = int32(0)
	v639 = F__Z26btr_cur_pessimistic_deleteP7dberr_tmP9btr_cur_tmbP5mtr_t(m, v15+int32(724), v634, v15+int32(728), v634, v634, v15)
	mBase = m.M
	v640 = m.ExcPending
	if v640 != 0 {
		goto L124
	} else {
		goto L147
	}
L146:
	;
	v650 = int32(1)
	goto L130
L147:
	;
	v642 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 724, 4)))
	if v642 == int32(0) {
		v650 = int32(1)
		goto L130
	} else {
		goto L148
	}
L148:
	;
	if v642 != int32(14) {
		goto L129
	} else {
		goto L149
	}
L149:
	;
	v650 = int32(0)
	goto L130
L150:
	;
	v664 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 4)))
	if v664 != 0 {
		goto L154
	} else {
		goto L155
	}
L151:
	;
	F_dlfree(m, v651)
	mBase = m.M
	goto L150
L152:
	;
	v655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
	if v655 == int32(0) {
		goto L151
	} else {
		goto L153
	}
L153:
	;
	v659 = F_malloc_usable_size(m, v651)
	mBase = m.M
	v662 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v659))
	goto L151
L154:
	;
	F__Z18rtr_clean_rtr_infoP8rtr_infob(m, v664, int32(1))
	mBase = m.M
	v667 = m.ExcPending
	if v667 != 0 {
		goto L124
	} else {
		goto L157
	}
L155:
	;
	goto L156
L156:
	;
	v668 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 776, 4))) = v668
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 768, 8))) = int64(34359738368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 816, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 808, 4))) = v668
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 740, 4))) = v668
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 732, 4))) = v668
	F__ZN5mtr_t6commitEv(m, v15)
	mBase = m.M
	v681 = m.ExcPending
	if v681 != 0 {
		goto L124
	} else {
		goto L158
	}
L157:
	;
	goto L156
L158:
	;
	F__ZN5mtr_tD2Ev(m, v15)
	mBase = m.M
	v683 = m.ExcPending
	if v683 != 0 {
		goto L124
	} else {
		goto L159
	}
L159:
	;
	if v650 == int32(0) {
		goto L121
	} else {
		goto L160
	}
L160:
	;
	goto L1
L161:
	;
	goto L116
L162:
	;
	{
		m.ExcTag = uint32(v694)
		m.ExcVals[0] = uint64(v695)
		m.ExcPending = 1
	}
	goto L4
L163:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8))) = int64(50000000)
	v709 = m.G0
	v711 = v709 - int32(16)
	m.G0 = v711
	v713 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 8)))
	if v713 <= int64(0) {
		goto L167
	} else {
		goto L168
	}
L164:
	;
	goto L165
L165:
	;
	goto L118
L166:
	;
	v472 = v702
	goto L117
L167:
	;
	m.G0 = v711 + int32(16)
	goto L166
L168:
	;
	v717 = base.I64_div_u_s(v713, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 0, 8))) = v717
	v721 = v717*int64(3294967296) + v713
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v711)), 8, 4))) = uint32(v721)
	v723 = m.G1
	goto L169
L169:
	;
	v729 = F_clock_nanosleep(m, v711)
	mBase = m.M
	if v729 != 0 {
		goto L171
	} else {
		goto L172
	}
L170:
	;
	goto L167
L171:
	;
	v730 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v730)), 0, 4))) = v729
	v734 = int32(-1)
	goto L173
L172:
	;
	v734 = int32(0)
	goto L173
L173:
	;
	if v734 != int32(-1) {
		goto L167
	} else {
		goto L174
	}
L174:
	;
	v737 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v723)), 0, 4)))
	if v737 == int32(27) {
		goto L169
	} else {
		goto L175
	}
L175:
	;
	goto L170
L176:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL28sel_arg_and_weight_heuristicP15RANGE_OPT_PARAMP7SEL_ARGS2_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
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
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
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
	var v47 int32
	_ = v47
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int64
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v77 int64
	_ = v77
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v86 int64
	_ = v86
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2216, 4)))
	if v13 == v4 {
		v103 = v4
		m.G0 = v10 + int32(32)
		return v103
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4)))
		v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		if base.Ui32(v16+v17*v18) <= base.Ui32(v13) {
			v103 = v4
			m.G0 = v10 + int32(32)
			return v103
		} else {
			v22 = int32(1)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 10300, 4)))
			if v23 == int32(0) {
				v103 = v22
				m.G0 = v10 + int32(32)
				return v103
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 36, 4)))
				if v26 != 0 {
					v103 = v22
					m.G0 = v10 + int32(32)
					return v103
				} else {
					v27 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 28, 1))) = uint8(v27)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = int32(16257352)
					v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 28, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v31
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v31
					if v31 != 0 {
						F__ZN11Json_writer12start_objectEv(m, v31)
						mBase = m.M
						v37 = m.ExcPending
						if v37 != 0 {
							return int32(0)
						} else {
							v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v39 = v38
							v41 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v10, v39, int32(8699215))
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								v85 = int32(m.ExcTag)
								v86 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
								mBase = m.M
								v92 = m.ExcPending
								if v92 != 0 {
								} else {
									{
										m.ExcTag = uint32(v85)
										m.ExcVals[0] = uint64(v86)
										m.ExcPending = 1
									}
								}
								return int32(0)
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
								if v43 == int32(3) {
									v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
									v50 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v41, int32(8665052), v47+int32(24))
									mBase = m.M
									v51 = m.ExcPending
									if v51 != 0 {
										v76 = int32(m.ExcTag)
										v77 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
										} else {
											{
												m.ExcTag = uint32(v76)
												m.ExcVals[0] = uint64(v77)
												m.ExcPending = 1
											}
										}
										v85 = int32(m.ExcTag)
										v86 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
										} else {
											{
												m.ExcTag = uint32(v85)
												m.ExcVals[0] = uint64(v86)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
										if v55 == int32(3) {
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v62 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v41, int32(8665041), v59+int32(24))
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
												v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
													v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														v76 = int32(m.ExcTag)
														v77 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
														} else {
															{
																m.ExcTag = uint32(v76)
																m.ExcVals[0] = uint64(v77)
																m.ExcPending = 1
															}
														}
														v85 = int32(m.ExcTag)
														v86 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
														} else {
															{
																m.ExcTag = uint32(v85)
																m.ExcVals[0] = uint64(v86)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v95 = m.ExcPending
														if v95 != 0 {
															return int32(0)
														} else {
															v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
															mBase = m.M
															v99 = m.ExcPending
															if v99 != 0 {
																return int32(0)
															} else {
																v103 = v22
																m.G0 = v10 + int32(32)
																return v103
															}
														}
													}
												}
											}
										} else {
											F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v41, int32(8630998), v55)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
												v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
													v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														v76 = int32(m.ExcTag)
														v77 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
														} else {
															{
																m.ExcTag = uint32(v76)
																m.ExcVals[0] = uint64(v77)
																m.ExcPending = 1
															}
														}
														v85 = int32(m.ExcTag)
														v86 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
														} else {
															{
																m.ExcTag = uint32(v85)
																m.ExcVals[0] = uint64(v86)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v95 = m.ExcPending
														if v95 != 0 {
															return int32(0)
														} else {
															v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
															mBase = m.M
															v99 = m.ExcPending
															if v99 != 0 {
																return int32(0)
															} else {
																v103 = v22
																m.G0 = v10 + int32(32)
																return v103
															}
														}
													}
												}
											}
										}
									}
								} else {
									F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v41, int32(8631008), v43)
									mBase = m.M
									v54 = m.ExcPending
									if v54 != 0 {
										v76 = int32(m.ExcTag)
										v77 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
										mBase = m.M
										v81 = m.ExcPending
										if v81 != 0 {
										} else {
											{
												m.ExcTag = uint32(v76)
												m.ExcVals[0] = uint64(v77)
												m.ExcPending = 1
											}
										}
										v85 = int32(m.ExcTag)
										v86 = int64(m.ExcVals[0])
										m.ExcPending = 0
										m.G0 = v10
										v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
										mBase = m.M
										v92 = m.ExcPending
										if v92 != 0 {
										} else {
											{
												m.ExcTag = uint32(v85)
												m.ExcVals[0] = uint64(v86)
												m.ExcPending = 1
											}
										}
										return int32(0)
									} else {
										v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
										if v55 == int32(3) {
											v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
											v62 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v41, int32(8665041), v59+int32(24))
											mBase = m.M
											v63 = m.ExcPending
											if v63 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
												v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
													v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														v76 = int32(m.ExcTag)
														v77 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
														} else {
															{
																m.ExcTag = uint32(v76)
																m.ExcVals[0] = uint64(v77)
																m.ExcPending = 1
															}
														}
														v85 = int32(m.ExcTag)
														v86 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
														} else {
															{
																m.ExcTag = uint32(v85)
																m.ExcVals[0] = uint64(v86)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v95 = m.ExcPending
														if v95 != 0 {
															return int32(0)
														} else {
															v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
															mBase = m.M
															v99 = m.ExcPending
															if v99 != 0 {
																return int32(0)
															} else {
																v103 = v22
																m.G0 = v10 + int32(32)
																return v103
															}
														}
													}
												}
											}
										} else {
											F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v41, int32(8630998), v55)
											mBase = m.M
											v66 = m.ExcPending
											if v66 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
												v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
												mBase = m.M
												v70 = m.ExcPending
												if v70 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
													v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
													mBase = m.M
													v74 = m.ExcPending
													if v74 != 0 {
														v76 = int32(m.ExcTag)
														v77 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v81 = m.ExcPending
														if v81 != 0 {
														} else {
															{
																m.ExcTag = uint32(v76)
																m.ExcVals[0] = uint64(v77)
																m.ExcPending = 1
															}
														}
														v85 = int32(m.ExcTag)
														v86 = int64(m.ExcVals[0])
														m.ExcPending = 0
														m.G0 = v10
														v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v92 = m.ExcPending
														if v92 != 0 {
														} else {
															{
																m.ExcTag = uint32(v85)
																m.ExcVals[0] = uint64(v86)
																m.ExcPending = 1
															}
														}
														return int32(0)
													} else {
														v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
														mBase = m.M
														v95 = m.ExcPending
														if v95 != 0 {
															return int32(0)
														} else {
															v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
															mBase = m.M
															v99 = m.ExcPending
															if v99 != 0 {
																return int32(0)
															} else {
																v103 = v22
																m.G0 = v10 + int32(32)
																return v103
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
						v39 = v12
						v41 = F__ZN18Json_writer_objectC2EP3THDPKc(m, v10, v39, int32(8699215))
						mBase = m.M
						v42 = m.ExcPending
						if v42 != 0 {
							v85 = int32(m.ExcTag)
							v86 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
							mBase = m.M
							v92 = m.ExcPending
							if v92 != 0 {
							} else {
								{
									m.ExcTag = uint32(v85)
									m.ExcVals[0] = uint64(v86)
									m.ExcPending = 1
								}
							}
							return int32(0)
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
							if v43 == int32(3) {
								v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
								v50 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v41, int32(8665052), v47+int32(24))
								mBase = m.M
								v51 = m.ExcPending
								if v51 != 0 {
									v76 = int32(m.ExcTag)
									v77 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
									} else {
										{
											m.ExcTag = uint32(v76)
											m.ExcVals[0] = uint64(v77)
											m.ExcPending = 1
										}
									}
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
									if v55 == int32(3) {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										v62 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v41, int32(8665041), v59+int32(24))
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											v76 = int32(m.ExcTag)
											v77 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
											} else {
												{
													m.ExcTag = uint32(v76)
													m.ExcVals[0] = uint64(v77)
													m.ExcPending = 1
												}
											}
											v85 = int32(m.ExcTag)
											v86 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
											} else {
												{
													m.ExcTag = uint32(v85)
													m.ExcVals[0] = uint64(v86)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
											v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
												v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														return int32(0)
													} else {
														v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v99 = m.ExcPending
														if v99 != 0 {
															return int32(0)
														} else {
															v103 = v22
															m.G0 = v10 + int32(32)
															return v103
														}
													}
												}
											}
										}
									} else {
										F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v41, int32(8630998), v55)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											v76 = int32(m.ExcTag)
											v77 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
											} else {
												{
													m.ExcTag = uint32(v76)
													m.ExcVals[0] = uint64(v77)
													m.ExcPending = 1
												}
											}
											v85 = int32(m.ExcTag)
											v86 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
											} else {
												{
													m.ExcTag = uint32(v85)
													m.ExcVals[0] = uint64(v86)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
											v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
												v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														return int32(0)
													} else {
														v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v99 = m.ExcPending
														if v99 != 0 {
															return int32(0)
														} else {
															v103 = v22
															m.G0 = v10 + int32(32)
															return v103
														}
													}
												}
											}
										}
									}
								}
							} else {
								F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v41, int32(8631008), v43)
								mBase = m.M
								v54 = m.ExcPending
								if v54 != 0 {
									v76 = int32(m.ExcTag)
									v77 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
									mBase = m.M
									v81 = m.ExcPending
									if v81 != 0 {
									} else {
										{
											m.ExcTag = uint32(v76)
											m.ExcVals[0] = uint64(v77)
											m.ExcPending = 1
										}
									}
									v85 = int32(m.ExcTag)
									v86 = int64(m.ExcVals[0])
									m.ExcPending = 0
									m.G0 = v10
									v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
									mBase = m.M
									v92 = m.ExcPending
									if v92 != 0 {
									} else {
										{
											m.ExcTag = uint32(v85)
											m.ExcVals[0] = uint64(v86)
											m.ExcPending = 1
										}
									}
									return int32(0)
								} else {
									v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 56, 4)))
									if v55 == int32(3) {
										v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
										v62 = F__ZN18Json_writer_object3addEPKcRK25st_mysql_const_lex_string(m, v41, int32(8665041), v59+int32(24))
										mBase = m.M
										v63 = m.ExcPending
										if v63 != 0 {
											v76 = int32(m.ExcTag)
											v77 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
											} else {
												{
													m.ExcTag = uint32(v76)
													m.ExcVals[0] = uint64(v77)
													m.ExcPending = 1
												}
											}
											v85 = int32(m.ExcTag)
											v86 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
											} else {
												{
													m.ExcTag = uint32(v85)
													m.ExcVals[0] = uint64(v86)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
											v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
												v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														return int32(0)
													} else {
														v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v99 = m.ExcPending
														if v99 != 0 {
															return int32(0)
														} else {
															v103 = v22
															m.G0 = v10 + int32(32)
															return v103
														}
													}
												}
											}
										}
									} else {
										F__ZN18Json_writer_object3addIjvEERS_PKcT_(m, v41, int32(8630998), v55)
										mBase = m.M
										v66 = m.ExcPending
										if v66 != 0 {
											v76 = int32(m.ExcTag)
											v77 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
											mBase = m.M
											v81 = m.ExcPending
											if v81 != 0 {
											} else {
												{
													m.ExcTag = uint32(v76)
													m.ExcVals[0] = uint64(v77)
													m.ExcPending = 1
												}
											}
											v85 = int32(m.ExcTag)
											v86 = int64(m.ExcVals[0])
											m.ExcPending = 0
											m.G0 = v10
											v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
											mBase = m.M
											v92 = m.ExcPending
											if v92 != 0 {
											} else {
												{
													m.ExcTag = uint32(v85)
													m.ExcVals[0] = uint64(v86)
													m.ExcPending = 1
												}
											}
											return int32(0)
										} else {
											v68 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))))
											v69 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452791), v68)
											mBase = m.M
											v70 = m.ExcPending
											if v70 != 0 {
												v76 = int32(m.ExcTag)
												v77 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
												mBase = m.M
												v81 = m.ExcPending
												if v81 != 0 {
												} else {
													{
														m.ExcTag = uint32(v76)
														m.ExcVals[0] = uint64(v77)
														m.ExcPending = 1
													}
												}
												v85 = int32(m.ExcTag)
												v86 = int64(m.ExcVals[0])
												m.ExcPending = 0
												m.G0 = v10
												v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
												mBase = m.M
												v92 = m.ExcPending
												if v92 != 0 {
												} else {
													{
														m.ExcTag = uint32(v85)
														m.ExcVals[0] = uint64(v86)
														m.ExcPending = 1
													}
												}
												return int32(0)
											} else {
												v72 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 60, 4))))
												v73 = F__ZN18Json_writer_object3addIxvEERS_PKcT_(m, v41, int32(8452779), v72)
												mBase = m.M
												v74 = m.ExcPending
												if v74 != 0 {
													v76 = int32(m.ExcTag)
													v77 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v80 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v81 = m.ExcPending
													if v81 != 0 {
													} else {
														{
															m.ExcTag = uint32(v76)
															m.ExcVals[0] = uint64(v77)
															m.ExcPending = 1
														}
													}
													v85 = int32(m.ExcTag)
													v86 = int64(m.ExcVals[0])
													m.ExcPending = 0
													m.G0 = v10
													v91 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
													mBase = m.M
													v92 = m.ExcPending
													if v92 != 0 {
													} else {
														{
															m.ExcTag = uint32(v85)
															m.ExcVals[0] = uint64(v86)
															m.ExcPending = 1
														}
													}
													return int32(0)
												} else {
													v94 = F__ZN18Json_writer_objectD2Ev(m, v41)
													mBase = m.M
													v95 = m.ExcPending
													if v95 != 0 {
														return int32(0)
													} else {
														v98 = F__ZN18Json_writer_objectD2Ev(m, v10+int32(16))
														mBase = m.M
														v99 = m.ExcPending
														if v99 != 0 {
															return int32(0)
														} else {
															v103 = v22
															m.G0 = v10 + int32(32)
															return v103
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
func F__ZL28translog_callback_delete_allPKcS0_(m *base.Module, l0 int32, l1 int32) int32 {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v4 = m.G0
	v6 = v4 - int32(512)
	m.G0 = v6
	v10 = F_fn_format(m, v6, l1, l0, int32(8951523), int32(4))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		v15 = F_my_delete(m, v6, int32(16))
		v16 = m.ExcPending
		if v16 != 0 {
			return int32(0)
		} else {
			m.G0 = v6 + int32(512)
			return base.I32_extend8_s(v15)
		}
	}
}

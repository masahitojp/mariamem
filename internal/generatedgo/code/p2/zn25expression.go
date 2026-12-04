package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN25Expression_cache_tmptable9put_valueEP4Item(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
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
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int64
	_ = v39
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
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
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v73 int64
	_ = v73
	var v76 int64
	_ = v76
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v85 int64
	_ = v85
	var v91 int32
	_ = v91
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v99 int64
	_ = v99
	var v103 int64
	_ = v103
	var v104 int64
	_ = v104
	var v106 int64
	_ = v106
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v129 float64
	_ = v129
	var v130 int32
	_ = v130
	var v133 float64
	_ = v133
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
	var v148 int32
	_ = v148
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v159 int32
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v171 int32
	_ = v171
	var v172 int32
	_ = v172
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v187 int32
	_ = v187
	var v196 int32
	_ = v196
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
	if v8 != 0 {
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4))) = l1
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 116, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 228, 4)))
		v16 = int32(1)
		v19 = F__Z11fill_recordP3THDP5TABLEPP5FieldR4ListI4ItemEbbb(m, v12, v13, v14, v15, v16, v16, v16)
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16248, 4)))
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 556, 4)))
			if v25 == int32(5) {
				F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
				mBase = m.M
				v196 = m.ExcPending
				if v196 != 0 {
					return int32(0)
				} else {
					return int32(1)
				}
			} else {
				v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 36, 4)))
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 4, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 32, 4)))
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 3568, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 3568, 4))) = v33 + int32(1)
				v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 32, 4)))
				v39 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10112, 8)))
				v41 = v39 + int64(1)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 10112, 8))) = v41
				v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 48, 4)))
				v44 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4544, 8)))
				if base.Ui64(v44) < base.Ui64(v41) {
					F__ZN3THD31killed_for_exceeding_limit_rowsEv(m, v38)
					mBase = m.M
					v47 = m.ExcPending
					if v47 != 0 {
						return int32(0)
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1064, 4)))
						if v48 == int32(0) {
							v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 648, 4)))
							v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v30, v29)
							mBase = m.M
							v54 = m.ExcPending
							if v54 != 0 {
								return int32(0)
							} else {
								v112 = v53
								if v112 == int32(0) {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v176 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
									v178 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
									v187 = v176
									return v187
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 96, 4)))
									v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v121, v112, int32(3))
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										if v125 != 0 {
											v127 = base.B2i32(v112 != int32(135))
										} else {
											v127 = int32(0)
										}
										if v127 != 0 {
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
											m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
											mBase = m.M
											v159 = m.ExcPending
											if v159 != 0 {
												return int32(0)
											} else {
												F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
												mBase = m.M
												v196 = m.ExcPending
												if v196 != 0 {
													return int32(0)
												} else {
													return int32(1)
												}
											}
										} else {
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
											v129 = base.F64_convert_i32_u(v128)
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
											v133 = base.F64_div(v129, base.F64_add(v129, base.F64_convert_i32_u(v130)))
											if base.F64_lt(v133, float64(0.2)) != 0 {
												F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
												mBase = m.M
												v161 = m.ExcPending
												if v161 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												if base.F64_lt(v133, float64(0.7)) == int32(0) {
													v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
													v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
													v171 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v164, v165, v166, l0+int32(44), v112, int32(1), int32(0))
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return int32(0)
													} else {
														if v171 != 0 {
															F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																return int32(1)
															}
														} else {
															v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
															v176 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
															v178 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
															v187 = v176
															return v187
														}
													}
												} else {
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
													v142 = F__ZN7handler18ha_delete_all_rowsEv(m, v141)
													mBase = m.M
													v143 = m.ExcPending
													if v143 != 0 {
														return int32(0)
													} else {
														if v142 != 0 {
															v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
															v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
															v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
															v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
															m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																return int32(0)
															} else {
																F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	return int32(1)
																}
															}
														} else {
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4)))
															v147 = F__ZN7handler16ha_write_tmp_rowEPh(m, v145, v146)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
																return int32(0)
															} else {
																if v147 == int32(0) {
																	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																	v176 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
																	v178 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
																	v187 = v176
																	return v187
																} else {
																	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
																	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
																	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
																	m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
																	mBase = m.M
																	v159 = m.ExcPending
																	if v159 != 0 {
																		return int32(0)
																	} else {
																		F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
																		mBase = m.M
																		v196 = m.ExcPending
																		if v196 != 0 {
																			return int32(0)
																		} else {
																			return int32(1)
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
							v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
							v59 = m.G0
							v61 = v59 - int32(16)
							m.G0 = v61
							v64 = F_gettimeofday(m, v61)
							mBase = m.M
							if v64 == int32(0) {
								v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8)))
								v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
								v76 = v67 + v68*int64(1000000)
							} else {
								v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
								v76 = v73 + int64(1)
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v76
							m.G0 = v61 + int32(16)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 8))) = v76
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10640, 4)))
							if v83 != 0 {
								v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
								v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10648, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = v84 + (v76 - v85)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10640, 4))) = int32(0)
							} else {
							}
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 648, 4)))
							v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v30, v29)
							mBase = m.M
							v94 = m.ExcPending
							if v94 != 0 {
								return int32(0)
							} else {
								v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1064, 4)))
								v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 32, 4)))
								v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v99 + int64(1)
								v103 = F_my_timer_microseconds(m)
								mBase = m.M
								v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 8)))
								v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8))) = v103 - v104 + v106
								F__Z24process_gap_time_trackerP3THDy(m, v97, v103)
								mBase = m.M
								v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4)))
								if v110 != 0 {
									F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v97, v110, v103)
									mBase = m.M
								} else {
								}
								v112 = v93
								if v112 == int32(0) {
									v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v176 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
									v178 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
									v187 = v176
									return v187
								} else {
									v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
									v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
									v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
									v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 96, 4)))
									v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v121, v112, int32(3))
									mBase = m.M
									v126 = m.ExcPending
									if v126 != 0 {
										return int32(0)
									} else {
										if v125 != 0 {
											v127 = base.B2i32(v112 != int32(135))
										} else {
											v127 = int32(0)
										}
										if v127 != 0 {
											v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
											v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
											v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
											v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
											m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
											mBase = m.M
											v159 = m.ExcPending
											if v159 != 0 {
												return int32(0)
											} else {
												F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
												mBase = m.M
												v196 = m.ExcPending
												if v196 != 0 {
													return int32(0)
												} else {
													return int32(1)
												}
											}
										} else {
											v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
											v129 = base.F64_convert_i32_u(v128)
											v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
											v133 = base.F64_div(v129, base.F64_add(v129, base.F64_convert_i32_u(v130)))
											if base.F64_lt(v133, float64(0.2)) != 0 {
												F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
												mBase = m.M
												v161 = m.ExcPending
												if v161 != 0 {
													return int32(0)
												} else {
													return int32(0)
												}
											} else {
												if base.F64_lt(v133, float64(0.7)) == int32(0) {
													v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
													v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
													v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
													v171 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v164, v165, v166, l0+int32(44), v112, int32(1), int32(0))
													mBase = m.M
													v172 = m.ExcPending
													if v172 != 0 {
														return int32(0)
													} else {
														if v171 != 0 {
															F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																return int32(1)
															}
														} else {
															v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
															v176 = int32(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
															v178 = int32(1)
															*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
															v187 = v176
															return v187
														}
													}
												} else {
													v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
													v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
													v142 = F__ZN7handler18ha_delete_all_rowsEv(m, v141)
													mBase = m.M
													v143 = m.ExcPending
													if v143 != 0 {
														return int32(0)
													} else {
														if v142 != 0 {
															v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
															v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
															v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
															v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
															m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
															mBase = m.M
															v159 = m.ExcPending
															if v159 != 0 {
																return int32(0)
															} else {
																F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
																mBase = m.M
																v196 = m.ExcPending
																if v196 != 0 {
																	return int32(0)
																} else {
																	return int32(1)
																}
															}
														} else {
															v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
															v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
															v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4)))
															v147 = F__ZN7handler16ha_write_tmp_rowEPh(m, v145, v146)
															mBase = m.M
															v148 = m.ExcPending
															if v148 != 0 {
																return int32(0)
															} else {
																if v147 == int32(0) {
																	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																	v176 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
																	v178 = int32(1)
																	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
																	v187 = v176
																	return v187
																} else {
																	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
																	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
																	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
																	m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
																	mBase = m.M
																	v159 = m.ExcPending
																	if v159 != 0 {
																		return int32(0)
																	} else {
																		F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
																		mBase = m.M
																		v196 = m.ExcPending
																		if v196 != 0 {
																			return int32(0)
																		} else {
																			return int32(1)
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
				} else {
					v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1064, 4)))
					if v48 == int32(0) {
						v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 648, 4)))
						v53 = m.T0[v52].(func(*base.Module, int32, int32) int32)(m, v30, v29)
						mBase = m.M
						v54 = m.ExcPending
						if v54 != 0 {
							return int32(0)
						} else {
							v112 = v53
							if v112 == int32(0) {
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v176 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
								v178 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
								v187 = v176
								return v187
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 96, 4)))
								v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v121, v112, int32(3))
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									return int32(0)
								} else {
									if v125 != 0 {
										v127 = base.B2i32(v112 != int32(135))
									} else {
										v127 = int32(0)
									}
									if v127 != 0 {
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
										m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											return int32(0)
										} else {
											F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												return int32(1)
											}
										}
									} else {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
										v129 = base.F64_convert_i32_u(v128)
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
										v133 = base.F64_div(v129, base.F64_add(v129, base.F64_convert_i32_u(v130)))
										if base.F64_lt(v133, float64(0.2)) != 0 {
											F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
											mBase = m.M
											v161 = m.ExcPending
											if v161 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											if base.F64_lt(v133, float64(0.7)) == int32(0) {
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												v171 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v164, v165, v166, l0+int32(44), v112, int32(1), int32(0))
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													if v171 != 0 {
														F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															return int32(1)
														}
													} else {
														v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v176 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
														v178 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
														v187 = v176
														return v187
													}
												}
											} else {
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
												v142 = F__ZN7handler18ha_delete_all_rowsEv(m, v141)
												mBase = m.M
												v143 = m.ExcPending
												if v143 != 0 {
													return int32(0)
												} else {
													if v142 != 0 {
														v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
														m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
														mBase = m.M
														v159 = m.ExcPending
														if v159 != 0 {
															return int32(0)
														} else {
															F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																return int32(1)
															}
														}
													} else {
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
														v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4)))
														v147 = F__ZN7handler16ha_write_tmp_rowEPh(m, v145, v146)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															return int32(0)
														} else {
															if v147 == int32(0) {
																v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v176 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
																v178 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
																v187 = v176
																return v187
															} else {
																v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
																v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
																v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
																m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
																mBase = m.M
																v159 = m.ExcPending
																if v159 != 0 {
																	return int32(0)
																} else {
																	F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
																	mBase = m.M
																	v196 = m.ExcPending
																	if v196 != 0 {
																		return int32(0)
																	} else {
																		return int32(1)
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
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
						v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55)), 32, 4)))
						v59 = m.G0
						v61 = v59 - int32(16)
						m.G0 = v61
						v64 = F_gettimeofday(m, v61)
						mBase = m.M
						if v64 == int32(0) {
							v67 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 8)))
							v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 0, 8)))
							v76 = v67 + v68*int64(1000000)
						} else {
							v73 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8)))
							v76 = v73 + int64(1)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27396856, 0, 8))) = v76
						m.G0 = v61 + int32(16)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48)), 16, 8))) = v76
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10640, 4)))
						if v83 != 0 {
							v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
							v85 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10648, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8))) = v84 + (v76 - v85)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 10640, 4))) = int32(0)
						} else {
						}
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 648, 4)))
						v93 = m.T0[v92].(func(*base.Module, int32, int32) int32)(m, v30, v29)
						mBase = m.M
						v94 = m.ExcPending
						if v94 != 0 {
							return int32(0)
						} else {
							v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 1064, 4)))
							v96 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 8, 4)))
							v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 32, 4)))
							v99 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 0, 8))) = v99 + int64(1)
							v103 = F_my_timer_microseconds(m)
							mBase = m.M
							v104 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 16, 8)))
							v106 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 8, 8))) = v103 - v104 + v106
							F__Z24process_gap_time_trackerP3THDy(m, v97, v103)
							mBase = m.M
							v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v95)), 24, 4)))
							if v110 != 0 {
								F__Z23attach_gap_time_trackerP3THDP16Gap_time_trackery(m, v97, v110, v103)
								mBase = m.M
							} else {
							}
							v112 = v93
							if v112 == int32(0) {
								v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v176 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
								v178 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
								v187 = v176
								return v187
							} else {
								v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
								v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 4, 4)))
								v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 0, 4)))
								v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 96, 4)))
								v125 = m.T0[v124].(func(*base.Module, int32, int32, int32) int32)(m, v121, v112, int32(3))
								mBase = m.M
								v126 = m.ExcPending
								if v126 != 0 {
									return int32(0)
								} else {
									if v125 != 0 {
										v127 = base.B2i32(v112 != int32(135))
									} else {
										v127 = int32(0)
									}
									if v127 != 0 {
										v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
										v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
										v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
										v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
										m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
										mBase = m.M
										v159 = m.ExcPending
										if v159 != 0 {
											return int32(0)
										} else {
											F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
											mBase = m.M
											v196 = m.ExcPending
											if v196 != 0 {
												return int32(0)
											} else {
												return int32(1)
											}
										}
									} else {
										v128 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 236, 4)))
										v129 = base.F64_convert_i32_u(v128)
										v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 240, 4)))
										v133 = base.F64_div(v129, base.F64_add(v129, base.F64_convert_i32_u(v130)))
										if base.F64_lt(v133, float64(0.2)) != 0 {
											F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
											mBase = m.M
											v161 = m.ExcPending
											if v161 != 0 {
												return int32(0)
											} else {
												return int32(0)
											}
										} else {
											if base.F64_lt(v133, float64(0.7)) == int32(0) {
												v164 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
												v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
												v171 = F__Z35create_internal_tmp_table_from_heapP3THDP5TABLEP18st_maria_columndefPS4_ibPb(m, v164, v165, v166, l0+int32(44), v112, int32(1), int32(0))
												mBase = m.M
												v172 = m.ExcPending
												if v172 != 0 {
													return int32(0)
												} else {
													if v171 != 0 {
														F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
														mBase = m.M
														v196 = m.ExcPending
														if v196 != 0 {
															return int32(0)
														} else {
															return int32(1)
														}
													} else {
														v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v176 = int32(0)
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
														v178 = int32(1)
														*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
														v187 = v176
														return v187
													}
												}
											} else {
												v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
												v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 4, 4)))
												v142 = F__ZN7handler18ha_delete_all_rowsEv(m, v141)
												mBase = m.M
												v143 = m.ExcPending
												if v143 != 0 {
													return int32(0)
												} else {
													if v142 != 0 {
														v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
														v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
														v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
														m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
														mBase = m.M
														v159 = m.ExcPending
														if v159 != 0 {
															return int32(0)
														} else {
															F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
															mBase = m.M
															v196 = m.ExcPending
															if v196 != 0 {
																return int32(0)
															} else {
																return int32(1)
															}
														}
													} else {
														v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
														v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 4, 4)))
														v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 36, 4)))
														v147 = F__ZN7handler16ha_write_tmp_rowEPh(m, v145, v146)
														mBase = m.M
														v148 = m.ExcPending
														if v148 != 0 {
															return int32(0)
														} else {
															if v147 == int32(0) {
																v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v176 = int32(0)
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 472, 4))) = v176
																v178 = int32(1)
																*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 145, 1))) = uint8(v178)
																v187 = v176
																return v187
															} else {
																v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 128, 4)))
																v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 4, 4)))
																v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 0, 4)))
																v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 40, 4)))
																m.T0[v157].(func(*base.Module, int32, int32, int32))(m, v154, v112, int32(0))
																mBase = m.M
																v159 = m.ExcPending
																if v159 != 0 {
																	return int32(0)
																} else {
																	F__ZN25Expression_cache_tmptable13disable_cacheEv(m, l0)
																	mBase = m.M
																	v196 = m.ExcPending
																	if v196 != 0 {
																		return int32(0)
																	} else {
																		return int32(1)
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
	} else {
		v187 = int32(0)
		return v187
	}
}

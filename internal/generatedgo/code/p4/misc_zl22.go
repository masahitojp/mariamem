package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL22buf_read_release_countP11buf_block_tm(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v46 int64
	_ = v46
	v4 = m.G0
	if l0|l1 == int32(0) {
		return
	} else {
		v9 = F___pthread_mutex_lock(m, int32(18740096))
		mBase = m.M
		if l0 != 0 {
			F__Z32buf_LRU_block_free_non_file_pageP11buf_block_t(m, l0)
			mBase = m.M
			v11 = m.ExcPending
			if v11 != 0 {
				m.ExcPending = 0
				m.G0 = v4
				F__ZSt9terminatev(m)
				mBase = m.M
				v36 = m.ExcPending
				if v36 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if l1 != 0 {
					v12 = int32(27617400)
					v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4))) = v14 + int32(1)
					v18 = int32(18739896)
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739896, 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739896, 0, 4))) = v20 + l1
				} else {
				}
				v24 = F___pthread_mutex_unlock(m, int32(18740096))
				mBase = m.M
				if l1 == int32(0) {
					return
				} else {
					v27 = m.G1
					v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(372))), 0, 4)))
					if v30 == int32(0) {
						return
					} else {
						v39 = F__Z10thd_to_trxPK3THD(m, v30)
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
							return
						} else {
							if v39 == int32(0) {
							} else {
								v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1468, 4)))
								if v43 == int32(0) {
								} else {
									v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8))) = v46 + base.I64_extend_i32_u(l1)
								}
							}
							return
						}
					}
				}
			}
		} else {
			if l1 != 0 {
				v12 = int32(27617400)
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27617400, 0, 4))) = v14 + int32(1)
				v18 = int32(18739896)
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739896, 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739896, 0, 4))) = v20 + l1
			} else {
			}
			v24 = F___pthread_mutex_unlock(m, int32(18740096))
			mBase = m.M
			if l1 == int32(0) {
				return
			} else {
				v27 = m.G1
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+int32(372))), 0, 4)))
				if v30 == int32(0) {
					return
				} else {
					v39 = F__Z10thd_to_trxPK3THD(m, v30)
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						if v39 == int32(0) {
						} else {
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 1468, 4)))
							if v43 == int32(0) {
							} else {
								v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 32, 8))) = v46 + base.I64_extend_i32_u(l1)
							}
						}
						return
					}
				}
			}
		}
	}
}
func F__ZL22check_query_cache_typeP7sys_varP3THDP7set_var(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int64
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27405328, 0, 4)))
	if v5 == int32(1) {
		v23 = int32(1924)
		v24 = int32(0)
		F_my_error(m, v23, v24, v24)
		mBase = m.M
		v29 = m.ExcPending
		if v29 != 0 {
			return int32(0)
		} else {
			v31 = int32(1)
			return v31
		}
	} else {
		v9 = int32(0)
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
		if v10 == int32(2) {
			v31 = v9
			return v31
		} else {
			v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27401216, 0, 4)))
			if v14 != 0 {
				v31 = v9
				return v31
			} else {
				v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if v15 == int32(0) {
					v31 = v9
					return v31
				} else {
					v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 8)))
					if v18 == int64(0) {
						v31 = v9
						return v31
					} else {
						v23 = int32(1925)
						v24 = int32(0)
						F_my_error(m, v23, v24, v24)
						mBase = m.M
						v29 = m.ExcPending
						if v29 != 0 {
							return int32(0)
						} else {
							v31 = int32(1)
							return v31
						}
					}
				}
			}
		}
	}
}
func F__ZL22fil_tablespace_iteratePKcmR16AbstractCallbackS0_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v59 int32
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v89 int64
	_ = v89
	var v93 int32
	_ = v93
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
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
	var v190 int32
	_ = v190
	var v194 int32
	_ = v194
	var v197 int64
	_ = v197
	var v199 int32
	_ = v199
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v210 int64
	_ = v210
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v220 int32
	_ = v220
	var v223 int64
	_ = v223
	var v226 int32
	_ = v226
	var v232 int32
	_ = v232
	var v233 int32
	_ = v233
	var v238 int32
	_ = v238
	var v239 int32
	_ = v239
	var v240 int32
	_ = v240
	var v241 int64
	_ = v241
	var v245 int32
	_ = v245
	var v251 int32
	_ = v251
	var v256 int32
	_ = v256
	var v258 int32
	_ = v258
	var v259 int32
	_ = v259
	var v260 int32
	_ = v260
	var v264 int32
	_ = v264
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int64
	_ = v279
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v302 int64
	_ = v302
	var v306 int32
	_ = v306
	var v309 int32
	_ = v309
	var v311 int32
	_ = v311
	var v313 int32
	_ = v313
	var v317 int32
	_ = v317
	var v318 int32
	_ = v318
	var v322 int32
	_ = v322
	var v326 int32
	_ = v326
	var v329 int64
	_ = v329
	var v334 int32
	_ = v334
	var v338 int32
	_ = v338
	var v341 int64
	_ = v341
	var v346 int32
	_ = v346
	var v350 int32
	_ = v350
	var v353 int64
	_ = v353
	var v355 int32
	_ = v355
	v12 = m.G0
	v14 = v12 - int32(160)
	m.G0 = v14
	if l1 != 0 {
		v19 = F__Z17fil_make_filepathPKc12table_name_t12ib_extentionb(m, l3, l0, int32(1), base.B2i32(l3 != int32(0)))
		mBase = m.M
		v22 = m.ExcPending
		if v22 != 0 {
			return int32(0)
		} else {
			if v19 == int32(0) {
				v355 = int32(13)
				m.G0 = v14 + int32(160)
				return v355
			} else {
				v30 = F__Z44os_file_create_simple_no_error_handling_funcPKc16os_file_create_tmbPb(m, v19, int32(444), int32(0), v14+int32(16))
				mBase = m.M
				v31 = m.ExcPending
				if v31 != 0 {
					return int32(0)
				} else {
					v32 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 1))))
					if v32 == int32(0) {
						v37 = F__Z22os_file_get_last_errorbb(m, int32(1), int32(0))
						mBase = m.M
						v38 = m.ExcPending
						if v38 != 0 {
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v19
							F__Z15sql_print_errorPKcz(m, int32(8947226), v14)
							mBase = m.M
							v42 = m.ExcPending
							if v42 != 0 {
								return int32(0)
							} else {
								if v19 == int32(0) {
								} else {
									v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
									if v46 == int32(0) {
									} else {
										v50 = F_malloc_usable_size(m, v19)
										mBase = m.M
										v53 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v50))
									}
								}
								F_dlfree(m, v19)
								mBase = m.M
								v355 = int32(41)
								m.G0 = v14 + int32(160)
								return v355
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v19
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = v30
						v58 = F__Z16os_file_get_sizei(m, v30)
						mBase = m.M
						v59 = m.ExcPending
						if v59 != 0 {
							return int32(0)
						} else {
							if v58 == int64(-1) {
								F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8818488), int32(8702013), int32(4503))
								mBase = m.M
								v256 = m.ExcPending
								if v256 != 0 {
									return int32(0)
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
								v68 = F___wrap_posix_memalign(m, v14+int32(16), v65, v65<<(uint(int32(1))%32))
								mBase = m.M
								v69 = m.ExcPending
								if v69 != 0 {
									return int32(0)
								} else {
									v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
									v73 = F___wrap_calloc(m, int32(1), int32(224))
									mBase = m.M
									v74 = m.ExcPending
									if v74 != 0 {
										return int32(0)
									} else {
										if v68 != 0 {
											v76 = int32(0)
										} else {
											v76 = v70
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = v76
										v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
										v83 = F__Z17os_file_read_funcRK9IORequestiPvymPm(m, int32(16857248), v30, v76, int64(0), v81, int32(0))
										mBase = m.M
										v84 = m.ExcPending
										if v84 != 0 {
											return int32(0)
										} else {
											if v83 != 0 {
												v313 = v83
												v317 = F__Z18os_file_close_funci(m, v30)
												mBase = m.M
												v318 = m.ExcPending
												if v318 != 0 {
													return int32(0)
												} else {
													if v76 == int32(0) {
													} else {
														v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v322 == int32(0) {
														} else {
															v326 = F_malloc_usable_size(m, v76)
															mBase = m.M
															v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
														}
													}
													F_dlfree(m, v76)
													mBase = m.M
													if v19 == int32(0) {
													} else {
														v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v334 == int32(0) {
														} else {
															v338 = F_malloc_usable_size(m, v19)
															mBase = m.M
															v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
														}
													}
													F_dlfree(m, v19)
													mBase = m.M
													if v73 == int32(0) {
													} else {
														v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
														if v346 == int32(0) {
														} else {
															v350 = F_malloc_usable_size(m, v73)
															mBase = m.M
															v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
														}
													}
													F_dlfree(m, v73)
													mBase = m.M
													v355 = v313
													m.G0 = v14 + int32(160)
													return v355
												}
											} else {
												v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
												v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v85)), 8, 4)))
												v87 = m.T0[v86].(func(*base.Module, int32, int64, int32) int32)(m, l2, v58, v73)
												mBase = m.M
												v88 = m.ExcPending
												if v88 != 0 {
													return int32(0)
												} else {
													if v87 != 0 {
														v313 = v87
														v317 = F__Z18os_file_close_funci(m, v30)
														mBase = m.M
														v318 = m.ExcPending
														if v318 != 0 {
															return int32(0)
														} else {
															if v76 == int32(0) {
															} else {
																v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v322 == int32(0) {
																} else {
																	v326 = F_malloc_usable_size(m, v76)
																	mBase = m.M
																	v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																}
															}
															F_dlfree(m, v76)
															mBase = m.M
															if v19 == int32(0) {
															} else {
																v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v334 == int32(0) {
																} else {
																	v338 = F_malloc_usable_size(m, v19)
																	mBase = m.M
																	v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																}
															}
															F_dlfree(m, v19)
															mBase = m.M
															if v73 == int32(0) {
															} else {
																v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																if v346 == int32(0) {
																} else {
																	v350 = F_malloc_usable_size(m, v73)
																	mBase = m.M
																	v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																}
															}
															F_dlfree(m, v73)
															mBase = m.M
															v355 = v313
															m.G0 = v14 + int32(160)
															return v355
														}
													} else {
														v89 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4))))
														*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 0, 8))) = v89 << (uint(int64(32)) % 64)
														v93 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 2))))
														v94 = int64(0)
														atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v73, int32(16), 8))), uint64(v94))
														v97 = int32(0)
														base.AtomicStore32_16(m, v73, int32(30), v97)
														*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 176, 2))) = uint16(v97)
														base.AtomicStore32_16(m, v73, int32(178), v93)
														v104 = int32(1073741825)
														atomic.StoreUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v73, int32(180), 4))), uint32(v104))
														if v93 != 0 {
															v110 = int32(512) << (uint(v93) % 32)
														} else {
															v110 = v97
														}
														v111 = F__Z25fil_space_read_crypt_datamPKh(m, v110, v76)
														mBase = m.M
														v112 = m.ExcPending
														if v112 != 0 {
															return int32(0)
														} else {
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 32, 8))) = v58
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 24, 8))) = int64(0)
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v30
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4))) = v111
															*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 40, 8))) = v58
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = v19
															if v93 != 0 {
																v121 = int32(1)
															} else {
																v121 = l1
															}
															v124 = int32(1)
															v127 = int32(base.Ui32(v121) >> (uint(base.B2i32(v111 != int32(0))&base.B2i32(base.Ui32(v124) < base.Ui32(v121))) % 32))
															*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 48, 4))) = v127
															v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
															v135 = v132 * (v127 + v124)
															v136 = F___wrap_posix_memalign(m, v14+int32(156), v132, v135)
															mBase = m.M
															v137 = m.ExcPending
															if v137 != 0 {
																return int32(0)
															} else {
																v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
																if v136 != 0 {
																	v140 = int32(0)
																} else {
																	v140 = v139
																}
																*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4))) = v140
																if v111 != 0 {
																	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
																	v146 = F___wrap_posix_memalign(m, v14+int32(156), v145, v135)
																	mBase = m.M
																	v147 = m.ExcPending
																	if v147 != 0 {
																		return int32(0)
																	} else {
																		v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
																		if v146 != 0 {
																			v150 = int32(0)
																		} else {
																			v150 = v149
																		}
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = v150
																		v155 = F___wrap_posix_memalign(m, v14+int32(156), int32(64), v135)
																		mBase = m.M
																		v156 = m.ExcPending
																		if v156 != 0 {
																			return int32(0)
																		} else {
																			v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4)))
																			if v155 != 0 {
																				v159 = int32(0)
																			} else {
																				v159 = v158
																			}
																			v164 = v159
																			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v164
																			v167 = base.AtomicLoad32_16u(m, v73, int32(178))
																			if v167&int32(7) != 0 {
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = v140
																				v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
																				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 172, 4))) = v140 + v172
																			} else {
																			}
																			v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																			v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
																			v179 = m.T0[v178].(func(*base.Module, int32, int32, int32) int32)(m, l2, v14+int32(16), v73)
																			mBase = m.M
																			v180 = m.ExcPending
																			if v180 != 0 {
																				return int32(0)
																			} else {
																				v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
																				if v181 != 0 {
																					F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m, v14+int32(56))
																					mBase = m.M
																					v185 = m.ExcPending
																					if v185 != 0 {
																						return int32(0)
																					} else {
																						v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
																						if v186 == int32(0) {
																						} else {
																							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																							if v190 == int32(0) {
																							} else {
																								v194 = F_malloc_usable_size(m, v186)
																								mBase = m.M
																								v197 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v194))
																							}
																						}
																						F_dlfree(m, v186)
																						mBase = m.M
																						v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
																						if v199 == int32(0) {
																						} else {
																							v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																							if v203 == int32(0) {
																							} else {
																								v207 = F_malloc_usable_size(m, v199)
																								mBase = m.M
																								v210 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v207))
																							}
																						}
																						F_dlfree(m, v199)
																						mBase = m.M
																						v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
																						if v212 == int32(0) {
																						} else {
																							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																							if v216 == int32(0) {
																							} else {
																								v220 = F_malloc_usable_size(m, v212)
																								mBase = m.M
																								v223 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v220))
																							}
																						}
																						F_dlfree(m, v212)
																						mBase = m.M
																						if v179 != 0 {
																							v313 = v179
																							v317 = F__Z18os_file_close_funci(m, v30)
																							mBase = m.M
																							v318 = m.ExcPending
																							if v318 != 0 {
																								return int32(0)
																							} else {
																								if v76 == int32(0) {
																								} else {
																									v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																									if v322 == int32(0) {
																									} else {
																										v326 = F_malloc_usable_size(m, v76)
																										mBase = m.M
																										v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																									}
																								}
																								F_dlfree(m, v76)
																								mBase = m.M
																								if v19 == int32(0) {
																								} else {
																									v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																									if v334 == int32(0) {
																									} else {
																										v338 = F_malloc_usable_size(m, v19)
																										mBase = m.M
																										v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																									}
																								}
																								F_dlfree(m, v19)
																								mBase = m.M
																								if v73 == int32(0) {
																								} else {
																									v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																									if v346 == int32(0) {
																									} else {
																										v350 = F_malloc_usable_size(m, v73)
																										mBase = m.M
																										v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																									}
																								}
																								F_dlfree(m, v73)
																								mBase = m.M
																								v355 = v313
																								m.G0 = v14 + int32(160)
																								return v355
																							}
																						} else {
																							v226 = v14 + int32(16)
																							base.MemoryFill(m, v226, int32(0), int32(140))
																							v232 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v226)
																							mBase = m.M
																							v233 = m.ExcPending
																							if v233 != 0 {
																								return int32(0)
																							} else {
																								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8579159)
																								v238 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v232, v14+int32(156))
																								mBase = m.M
																								v239 = m.ExcPending
																								if v239 != 0 {
																									v240 = int32(m.ExcTag)
																									v241 = int64(m.ExcVals[0])
																									m.ExcPending = 0
																									m.G0 = v14
																									F__ZN2ib4infoD2Ev(m, v232)
																									mBase = m.M
																									v245 = m.ExcPending
																									if v245 != 0 {
																									} else {
																										{
																											m.ExcTag = uint32(v240)
																											m.ExcVals[0] = uint64(v241)
																											m.ExcPending = 1
																										}
																									}
																									return int32(0)
																								} else {
																									F__ZN2ib4infoD2Ev(m, v232)
																									mBase = m.M
																									v258 = m.ExcPending
																									if v258 != 0 {
																										return int32(0)
																									} else {
																										v259 = F__Z18os_file_flush_funci(m, v30)
																										mBase = m.M
																										v260 = m.ExcPending
																										if v260 != 0 {
																											return int32(0)
																										} else {
																											if v259 == int32(0) {
																												v264 = v14 + int32(16)
																												base.MemoryFill(m, v264, int32(0), int32(140))
																												v270 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v264)
																												mBase = m.M
																												v271 = m.ExcPending
																												if v271 != 0 {
																													return int32(0)
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8914594)
																													v276 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v270, v14+int32(156))
																													mBase = m.M
																													v277 = m.ExcPending
																													if v277 != 0 {
																														v278 = int32(m.ExcTag)
																														v279 = int64(m.ExcVals[0])
																														m.ExcPending = 0
																														m.G0 = v14
																														F__ZN2ib4infoD2Ev(m, v270)
																														mBase = m.M
																														v283 = m.ExcPending
																														if v283 != 0 {
																														} else {
																															{
																																m.ExcTag = uint32(v278)
																																m.ExcVals[0] = uint64(v279)
																																m.ExcPending = 1
																															}
																														}
																														return int32(0)
																													} else {
																														F__ZN2ib4infoD2Ev(m, v270)
																														mBase = m.M
																														v311 = m.ExcPending
																														if v311 != 0 {
																															return int32(0)
																														} else {
																															v313 = int32(100)
																															v317 = F__Z18os_file_close_funci(m, v30)
																															mBase = m.M
																															v318 = m.ExcPending
																															if v318 != 0 {
																																return int32(0)
																															} else {
																																if v76 == int32(0) {
																																} else {
																																	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																	if v322 == int32(0) {
																																	} else {
																																		v326 = F_malloc_usable_size(m, v76)
																																		mBase = m.M
																																		v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																																	}
																																}
																																F_dlfree(m, v76)
																																mBase = m.M
																																if v19 == int32(0) {
																																} else {
																																	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																	if v334 == int32(0) {
																																	} else {
																																		v338 = F_malloc_usable_size(m, v19)
																																		mBase = m.M
																																		v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																																	}
																																}
																																F_dlfree(m, v19)
																																mBase = m.M
																																if v73 == int32(0) {
																																} else {
																																	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																	if v346 == int32(0) {
																																	} else {
																																		v350 = F_malloc_usable_size(m, v73)
																																		mBase = m.M
																																		v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																																	}
																																}
																																F_dlfree(m, v73)
																																mBase = m.M
																																v355 = v313
																																m.G0 = v14 + int32(160)
																																return v355
																															}
																														}
																													}
																												}
																											} else {
																												v285 = int32(0)
																												v287 = v14 + int32(16)
																												base.MemoryFill(m, v287, v285, int32(140))
																												v293 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v287)
																												mBase = m.M
																												v294 = m.ExcPending
																												if v294 != 0 {
																													return int32(0)
																												} else {
																													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8913956)
																													v299 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v293, v14+int32(156))
																													mBase = m.M
																													v300 = m.ExcPending
																													if v300 != 0 {
																														v301 = int32(m.ExcTag)
																														v302 = int64(m.ExcVals[0])
																														m.ExcPending = 0
																														m.G0 = v14
																														F__ZN2ib4infoD2Ev(m, v293)
																														mBase = m.M
																														v306 = m.ExcPending
																														if v306 != 0 {
																														} else {
																															{
																																m.ExcTag = uint32(v301)
																																m.ExcVals[0] = uint64(v302)
																																m.ExcPending = 1
																															}
																														}
																														return int32(0)
																													} else {
																														F__ZN2ib4infoD2Ev(m, v293)
																														mBase = m.M
																														v309 = m.ExcPending
																														if v309 != 0 {
																															return int32(0)
																														} else {
																															v313 = v285
																															v317 = F__Z18os_file_close_funci(m, v30)
																															mBase = m.M
																															v318 = m.ExcPending
																															if v318 != 0 {
																																return int32(0)
																															} else {
																																if v76 == int32(0) {
																																} else {
																																	v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																	if v322 == int32(0) {
																																	} else {
																																		v326 = F_malloc_usable_size(m, v76)
																																		mBase = m.M
																																		v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																																	}
																																}
																																F_dlfree(m, v76)
																																mBase = m.M
																																if v19 == int32(0) {
																																} else {
																																	v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																	if v334 == int32(0) {
																																	} else {
																																		v338 = F_malloc_usable_size(m, v19)
																																		mBase = m.M
																																		v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																																	}
																																}
																																F_dlfree(m, v19)
																																mBase = m.M
																																if v73 == int32(0) {
																																} else {
																																	v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																	if v346 == int32(0) {
																																	} else {
																																		v350 = F_malloc_usable_size(m, v73)
																																		mBase = m.M
																																		v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																																	}
																																}
																																F_dlfree(m, v73)
																																mBase = m.M
																																v355 = v313
																																m.G0 = v14 + int32(160)
																																return v355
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
																					v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
																					if v186 == int32(0) {
																					} else {
																						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																						if v190 == int32(0) {
																						} else {
																							v194 = F_malloc_usable_size(m, v186)
																							mBase = m.M
																							v197 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v194))
																						}
																					}
																					F_dlfree(m, v186)
																					mBase = m.M
																					v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
																					if v199 == int32(0) {
																					} else {
																						v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																						if v203 == int32(0) {
																						} else {
																							v207 = F_malloc_usable_size(m, v199)
																							mBase = m.M
																							v210 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v207))
																						}
																					}
																					F_dlfree(m, v199)
																					mBase = m.M
																					v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
																					if v212 == int32(0) {
																					} else {
																						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																						if v216 == int32(0) {
																						} else {
																							v220 = F_malloc_usable_size(m, v212)
																							mBase = m.M
																							v223 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v220))
																						}
																					}
																					F_dlfree(m, v212)
																					mBase = m.M
																					if v179 != 0 {
																						v313 = v179
																						v317 = F__Z18os_file_close_funci(m, v30)
																						mBase = m.M
																						v318 = m.ExcPending
																						if v318 != 0 {
																							return int32(0)
																						} else {
																							if v76 == int32(0) {
																							} else {
																								v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																								if v322 == int32(0) {
																								} else {
																									v326 = F_malloc_usable_size(m, v76)
																									mBase = m.M
																									v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																								}
																							}
																							F_dlfree(m, v76)
																							mBase = m.M
																							if v19 == int32(0) {
																							} else {
																								v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																								if v334 == int32(0) {
																								} else {
																									v338 = F_malloc_usable_size(m, v19)
																									mBase = m.M
																									v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																								}
																							}
																							F_dlfree(m, v19)
																							mBase = m.M
																							if v73 == int32(0) {
																							} else {
																								v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																								if v346 == int32(0) {
																								} else {
																									v350 = F_malloc_usable_size(m, v73)
																									mBase = m.M
																									v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																								}
																							}
																							F_dlfree(m, v73)
																							mBase = m.M
																							v355 = v313
																							m.G0 = v14 + int32(160)
																							return v355
																						}
																					} else {
																						v226 = v14 + int32(16)
																						base.MemoryFill(m, v226, int32(0), int32(140))
																						v232 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v226)
																						mBase = m.M
																						v233 = m.ExcPending
																						if v233 != 0 {
																							return int32(0)
																						} else {
																							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8579159)
																							v238 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v232, v14+int32(156))
																							mBase = m.M
																							v239 = m.ExcPending
																							if v239 != 0 {
																								v240 = int32(m.ExcTag)
																								v241 = int64(m.ExcVals[0])
																								m.ExcPending = 0
																								m.G0 = v14
																								F__ZN2ib4infoD2Ev(m, v232)
																								mBase = m.M
																								v245 = m.ExcPending
																								if v245 != 0 {
																								} else {
																									{
																										m.ExcTag = uint32(v240)
																										m.ExcVals[0] = uint64(v241)
																										m.ExcPending = 1
																									}
																								}
																								return int32(0)
																							} else {
																								F__ZN2ib4infoD2Ev(m, v232)
																								mBase = m.M
																								v258 = m.ExcPending
																								if v258 != 0 {
																									return int32(0)
																								} else {
																									v259 = F__Z18os_file_flush_funci(m, v30)
																									mBase = m.M
																									v260 = m.ExcPending
																									if v260 != 0 {
																										return int32(0)
																									} else {
																										if v259 == int32(0) {
																											v264 = v14 + int32(16)
																											base.MemoryFill(m, v264, int32(0), int32(140))
																											v270 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v264)
																											mBase = m.M
																											v271 = m.ExcPending
																											if v271 != 0 {
																												return int32(0)
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8914594)
																												v276 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v270, v14+int32(156))
																												mBase = m.M
																												v277 = m.ExcPending
																												if v277 != 0 {
																													v278 = int32(m.ExcTag)
																													v279 = int64(m.ExcVals[0])
																													m.ExcPending = 0
																													m.G0 = v14
																													F__ZN2ib4infoD2Ev(m, v270)
																													mBase = m.M
																													v283 = m.ExcPending
																													if v283 != 0 {
																													} else {
																														{
																															m.ExcTag = uint32(v278)
																															m.ExcVals[0] = uint64(v279)
																															m.ExcPending = 1
																														}
																													}
																													return int32(0)
																												} else {
																													F__ZN2ib4infoD2Ev(m, v270)
																													mBase = m.M
																													v311 = m.ExcPending
																													if v311 != 0 {
																														return int32(0)
																													} else {
																														v313 = int32(100)
																														v317 = F__Z18os_file_close_funci(m, v30)
																														mBase = m.M
																														v318 = m.ExcPending
																														if v318 != 0 {
																															return int32(0)
																														} else {
																															if v76 == int32(0) {
																															} else {
																																v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																if v322 == int32(0) {
																																} else {
																																	v326 = F_malloc_usable_size(m, v76)
																																	mBase = m.M
																																	v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																																}
																															}
																															F_dlfree(m, v76)
																															mBase = m.M
																															if v19 == int32(0) {
																															} else {
																																v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																if v334 == int32(0) {
																																} else {
																																	v338 = F_malloc_usable_size(m, v19)
																																	mBase = m.M
																																	v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																																}
																															}
																															F_dlfree(m, v19)
																															mBase = m.M
																															if v73 == int32(0) {
																															} else {
																																v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																if v346 == int32(0) {
																																} else {
																																	v350 = F_malloc_usable_size(m, v73)
																																	mBase = m.M
																																	v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																																}
																															}
																															F_dlfree(m, v73)
																															mBase = m.M
																															v355 = v313
																															m.G0 = v14 + int32(160)
																															return v355
																														}
																													}
																												}
																											}
																										} else {
																											v285 = int32(0)
																											v287 = v14 + int32(16)
																											base.MemoryFill(m, v287, v285, int32(140))
																											v293 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v287)
																											mBase = m.M
																											v294 = m.ExcPending
																											if v294 != 0 {
																												return int32(0)
																											} else {
																												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8913956)
																												v299 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v293, v14+int32(156))
																												mBase = m.M
																												v300 = m.ExcPending
																												if v300 != 0 {
																													v301 = int32(m.ExcTag)
																													v302 = int64(m.ExcVals[0])
																													m.ExcPending = 0
																													m.G0 = v14
																													F__ZN2ib4infoD2Ev(m, v293)
																													mBase = m.M
																													v306 = m.ExcPending
																													if v306 != 0 {
																													} else {
																														{
																															m.ExcTag = uint32(v301)
																															m.ExcVals[0] = uint64(v302)
																															m.ExcPending = 1
																														}
																													}
																													return int32(0)
																												} else {
																													F__ZN2ib4infoD2Ev(m, v293)
																													mBase = m.M
																													v309 = m.ExcPending
																													if v309 != 0 {
																														return int32(0)
																													} else {
																														v313 = v285
																														v317 = F__Z18os_file_close_funci(m, v30)
																														mBase = m.M
																														v318 = m.ExcPending
																														if v318 != 0 {
																															return int32(0)
																														} else {
																															if v76 == int32(0) {
																															} else {
																																v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																if v322 == int32(0) {
																																} else {
																																	v326 = F_malloc_usable_size(m, v76)
																																	mBase = m.M
																																	v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																																}
																															}
																															F_dlfree(m, v76)
																															mBase = m.M
																															if v19 == int32(0) {
																															} else {
																																v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																if v334 == int32(0) {
																																} else {
																																	v338 = F_malloc_usable_size(m, v19)
																																	mBase = m.M
																																	v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																																}
																															}
																															F_dlfree(m, v19)
																															mBase = m.M
																															if v73 == int32(0) {
																															} else {
																																v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																																if v346 == int32(0) {
																																} else {
																																	v350 = F_malloc_usable_size(m, v73)
																																	mBase = m.M
																																	v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																																}
																															}
																															F_dlfree(m, v73)
																															mBase = m.M
																															v355 = v313
																															m.G0 = v14 + int32(160)
																															return v355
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
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4))) = int32(0)
																	v164 = int32(0)
																	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4))) = v164
																	v167 = base.AtomicLoad32_16u(m, v73, int32(178))
																	if v167&int32(7) != 0 {
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 168, 4))) = v140
																		v172 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
																		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 172, 4))) = v140 + v172
																	} else {
																	}
																	v177 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
																	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v177)), 16, 4)))
																	v179 = m.T0[v178].(func(*base.Module, int32, int32, int32) int32)(m, l2, v14+int32(16), v73)
																	mBase = m.M
																	v180 = m.ExcPending
																	if v180 != 0 {
																		return int32(0)
																	} else {
																		v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 56, 4)))
																		if v181 != 0 {
																			F__Z28fil_space_destroy_crypt_dataPP17fil_space_crypt_t(m, v14+int32(56))
																			mBase = m.M
																			v185 = m.ExcPending
																			if v185 != 0 {
																				return int32(0)
																			} else {
																				v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
																				if v186 == int32(0) {
																				} else {
																					v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																					if v190 == int32(0) {
																					} else {
																						v194 = F_malloc_usable_size(m, v186)
																						mBase = m.M
																						v197 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v194))
																					}
																				}
																				F_dlfree(m, v186)
																				mBase = m.M
																				v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
																				if v199 == int32(0) {
																				} else {
																					v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																					if v203 == int32(0) {
																					} else {
																						v207 = F_malloc_usable_size(m, v199)
																						mBase = m.M
																						v210 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v207))
																					}
																				}
																				F_dlfree(m, v199)
																				mBase = m.M
																				v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
																				if v212 == int32(0) {
																				} else {
																					v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																					if v216 == int32(0) {
																					} else {
																						v220 = F_malloc_usable_size(m, v212)
																						mBase = m.M
																						v223 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v220))
																					}
																				}
																				F_dlfree(m, v212)
																				mBase = m.M
																				if v179 != 0 {
																					v313 = v179
																					v317 = F__Z18os_file_close_funci(m, v30)
																					mBase = m.M
																					v318 = m.ExcPending
																					if v318 != 0 {
																						return int32(0)
																					} else {
																						if v76 == int32(0) {
																						} else {
																							v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																							if v322 == int32(0) {
																							} else {
																								v326 = F_malloc_usable_size(m, v76)
																								mBase = m.M
																								v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																							}
																						}
																						F_dlfree(m, v76)
																						mBase = m.M
																						if v19 == int32(0) {
																						} else {
																							v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																							if v334 == int32(0) {
																							} else {
																								v338 = F_malloc_usable_size(m, v19)
																								mBase = m.M
																								v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																							}
																						}
																						F_dlfree(m, v19)
																						mBase = m.M
																						if v73 == int32(0) {
																						} else {
																							v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																							if v346 == int32(0) {
																							} else {
																								v350 = F_malloc_usable_size(m, v73)
																								mBase = m.M
																								v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																							}
																						}
																						F_dlfree(m, v73)
																						mBase = m.M
																						v355 = v313
																						m.G0 = v14 + int32(160)
																						return v355
																					}
																				} else {
																					v226 = v14 + int32(16)
																					base.MemoryFill(m, v226, int32(0), int32(140))
																					v232 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v226)
																					mBase = m.M
																					v233 = m.ExcPending
																					if v233 != 0 {
																						return int32(0)
																					} else {
																						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8579159)
																						v238 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v232, v14+int32(156))
																						mBase = m.M
																						v239 = m.ExcPending
																						if v239 != 0 {
																							v240 = int32(m.ExcTag)
																							v241 = int64(m.ExcVals[0])
																							m.ExcPending = 0
																							m.G0 = v14
																							F__ZN2ib4infoD2Ev(m, v232)
																							mBase = m.M
																							v245 = m.ExcPending
																							if v245 != 0 {
																							} else {
																								{
																									m.ExcTag = uint32(v240)
																									m.ExcVals[0] = uint64(v241)
																									m.ExcPending = 1
																								}
																							}
																							return int32(0)
																						} else {
																							F__ZN2ib4infoD2Ev(m, v232)
																							mBase = m.M
																							v258 = m.ExcPending
																							if v258 != 0 {
																								return int32(0)
																							} else {
																								v259 = F__Z18os_file_flush_funci(m, v30)
																								mBase = m.M
																								v260 = m.ExcPending
																								if v260 != 0 {
																									return int32(0)
																								} else {
																									if v259 == int32(0) {
																										v264 = v14 + int32(16)
																										base.MemoryFill(m, v264, int32(0), int32(140))
																										v270 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v264)
																										mBase = m.M
																										v271 = m.ExcPending
																										if v271 != 0 {
																											return int32(0)
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8914594)
																											v276 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v270, v14+int32(156))
																											mBase = m.M
																											v277 = m.ExcPending
																											if v277 != 0 {
																												v278 = int32(m.ExcTag)
																												v279 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v14
																												F__ZN2ib4infoD2Ev(m, v270)
																												mBase = m.M
																												v283 = m.ExcPending
																												if v283 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v278)
																														m.ExcVals[0] = uint64(v279)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												F__ZN2ib4infoD2Ev(m, v270)
																												mBase = m.M
																												v311 = m.ExcPending
																												if v311 != 0 {
																													return int32(0)
																												} else {
																													v313 = int32(100)
																													v317 = F__Z18os_file_close_funci(m, v30)
																													mBase = m.M
																													v318 = m.ExcPending
																													if v318 != 0 {
																														return int32(0)
																													} else {
																														if v76 == int32(0) {
																														} else {
																															v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																															if v322 == int32(0) {
																															} else {
																																v326 = F_malloc_usable_size(m, v76)
																																mBase = m.M
																																v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																															}
																														}
																														F_dlfree(m, v76)
																														mBase = m.M
																														if v19 == int32(0) {
																														} else {
																															v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																															if v334 == int32(0) {
																															} else {
																																v338 = F_malloc_usable_size(m, v19)
																																mBase = m.M
																																v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																															}
																														}
																														F_dlfree(m, v19)
																														mBase = m.M
																														if v73 == int32(0) {
																														} else {
																															v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																															if v346 == int32(0) {
																															} else {
																																v350 = F_malloc_usable_size(m, v73)
																																mBase = m.M
																																v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																															}
																														}
																														F_dlfree(m, v73)
																														mBase = m.M
																														v355 = v313
																														m.G0 = v14 + int32(160)
																														return v355
																													}
																												}
																											}
																										}
																									} else {
																										v285 = int32(0)
																										v287 = v14 + int32(16)
																										base.MemoryFill(m, v287, v285, int32(140))
																										v293 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v287)
																										mBase = m.M
																										v294 = m.ExcPending
																										if v294 != 0 {
																											return int32(0)
																										} else {
																											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8913956)
																											v299 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v293, v14+int32(156))
																											mBase = m.M
																											v300 = m.ExcPending
																											if v300 != 0 {
																												v301 = int32(m.ExcTag)
																												v302 = int64(m.ExcVals[0])
																												m.ExcPending = 0
																												m.G0 = v14
																												F__ZN2ib4infoD2Ev(m, v293)
																												mBase = m.M
																												v306 = m.ExcPending
																												if v306 != 0 {
																												} else {
																													{
																														m.ExcTag = uint32(v301)
																														m.ExcVals[0] = uint64(v302)
																														m.ExcPending = 1
																													}
																												}
																												return int32(0)
																											} else {
																												F__ZN2ib4infoD2Ev(m, v293)
																												mBase = m.M
																												v309 = m.ExcPending
																												if v309 != 0 {
																													return int32(0)
																												} else {
																													v313 = v285
																													v317 = F__Z18os_file_close_funci(m, v30)
																													mBase = m.M
																													v318 = m.ExcPending
																													if v318 != 0 {
																														return int32(0)
																													} else {
																														if v76 == int32(0) {
																														} else {
																															v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																															if v322 == int32(0) {
																															} else {
																																v326 = F_malloc_usable_size(m, v76)
																																mBase = m.M
																																v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																															}
																														}
																														F_dlfree(m, v76)
																														mBase = m.M
																														if v19 == int32(0) {
																														} else {
																															v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																															if v334 == int32(0) {
																															} else {
																																v338 = F_malloc_usable_size(m, v19)
																																mBase = m.M
																																v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																															}
																														}
																														F_dlfree(m, v19)
																														mBase = m.M
																														if v73 == int32(0) {
																														} else {
																															v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																															if v346 == int32(0) {
																															} else {
																																v350 = F_malloc_usable_size(m, v73)
																																mBase = m.M
																																v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																															}
																														}
																														F_dlfree(m, v73)
																														mBase = m.M
																														v355 = v313
																														m.G0 = v14 + int32(160)
																														return v355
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
																			v186 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 64, 4)))
																			if v186 == int32(0) {
																			} else {
																				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																				if v190 == int32(0) {
																				} else {
																					v194 = F_malloc_usable_size(m, v186)
																					mBase = m.M
																					v197 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v194))
																				}
																			}
																			F_dlfree(m, v186)
																			mBase = m.M
																			v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 60, 4)))
																			if v199 == int32(0) {
																			} else {
																				v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																				if v203 == int32(0) {
																				} else {
																					v207 = F_malloc_usable_size(m, v199)
																					mBase = m.M
																					v210 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v207))
																				}
																			}
																			F_dlfree(m, v199)
																			mBase = m.M
																			v212 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 52, 4)))
																			if v212 == int32(0) {
																			} else {
																				v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																				if v216 == int32(0) {
																				} else {
																					v220 = F_malloc_usable_size(m, v212)
																					mBase = m.M
																					v223 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v220))
																				}
																			}
																			F_dlfree(m, v212)
																			mBase = m.M
																			if v179 != 0 {
																				v313 = v179
																				v317 = F__Z18os_file_close_funci(m, v30)
																				mBase = m.M
																				v318 = m.ExcPending
																				if v318 != 0 {
																					return int32(0)
																				} else {
																					if v76 == int32(0) {
																					} else {
																						v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																						if v322 == int32(0) {
																						} else {
																							v326 = F_malloc_usable_size(m, v76)
																							mBase = m.M
																							v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																						}
																					}
																					F_dlfree(m, v76)
																					mBase = m.M
																					if v19 == int32(0) {
																					} else {
																						v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																						if v334 == int32(0) {
																						} else {
																							v338 = F_malloc_usable_size(m, v19)
																							mBase = m.M
																							v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																						}
																					}
																					F_dlfree(m, v19)
																					mBase = m.M
																					if v73 == int32(0) {
																					} else {
																						v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																						if v346 == int32(0) {
																						} else {
																							v350 = F_malloc_usable_size(m, v73)
																							mBase = m.M
																							v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																						}
																					}
																					F_dlfree(m, v73)
																					mBase = m.M
																					v355 = v313
																					m.G0 = v14 + int32(160)
																					return v355
																				}
																			} else {
																				v226 = v14 + int32(16)
																				base.MemoryFill(m, v226, int32(0), int32(140))
																				v232 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v226)
																				mBase = m.M
																				v233 = m.ExcPending
																				if v233 != 0 {
																					return int32(0)
																				} else {
																					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8579159)
																					v238 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v232, v14+int32(156))
																					mBase = m.M
																					v239 = m.ExcPending
																					if v239 != 0 {
																						v240 = int32(m.ExcTag)
																						v241 = int64(m.ExcVals[0])
																						m.ExcPending = 0
																						m.G0 = v14
																						F__ZN2ib4infoD2Ev(m, v232)
																						mBase = m.M
																						v245 = m.ExcPending
																						if v245 != 0 {
																						} else {
																							{
																								m.ExcTag = uint32(v240)
																								m.ExcVals[0] = uint64(v241)
																								m.ExcPending = 1
																							}
																						}
																						return int32(0)
																					} else {
																						F__ZN2ib4infoD2Ev(m, v232)
																						mBase = m.M
																						v258 = m.ExcPending
																						if v258 != 0 {
																							return int32(0)
																						} else {
																							v259 = F__Z18os_file_flush_funci(m, v30)
																							mBase = m.M
																							v260 = m.ExcPending
																							if v260 != 0 {
																								return int32(0)
																							} else {
																								if v259 == int32(0) {
																									v264 = v14 + int32(16)
																									base.MemoryFill(m, v264, int32(0), int32(140))
																									v270 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v264)
																									mBase = m.M
																									v271 = m.ExcPending
																									if v271 != 0 {
																										return int32(0)
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8914594)
																										v276 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v270, v14+int32(156))
																										mBase = m.M
																										v277 = m.ExcPending
																										if v277 != 0 {
																											v278 = int32(m.ExcTag)
																											v279 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v14
																											F__ZN2ib4infoD2Ev(m, v270)
																											mBase = m.M
																											v283 = m.ExcPending
																											if v283 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v278)
																													m.ExcVals[0] = uint64(v279)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											F__ZN2ib4infoD2Ev(m, v270)
																											mBase = m.M
																											v311 = m.ExcPending
																											if v311 != 0 {
																												return int32(0)
																											} else {
																												v313 = int32(100)
																												v317 = F__Z18os_file_close_funci(m, v30)
																												mBase = m.M
																												v318 = m.ExcPending
																												if v318 != 0 {
																													return int32(0)
																												} else {
																													if v76 == int32(0) {
																													} else {
																														v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																														if v322 == int32(0) {
																														} else {
																															v326 = F_malloc_usable_size(m, v76)
																															mBase = m.M
																															v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																														}
																													}
																													F_dlfree(m, v76)
																													mBase = m.M
																													if v19 == int32(0) {
																													} else {
																														v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																														if v334 == int32(0) {
																														} else {
																															v338 = F_malloc_usable_size(m, v19)
																															mBase = m.M
																															v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																														}
																													}
																													F_dlfree(m, v19)
																													mBase = m.M
																													if v73 == int32(0) {
																													} else {
																														v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																														if v346 == int32(0) {
																														} else {
																															v350 = F_malloc_usable_size(m, v73)
																															mBase = m.M
																															v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																														}
																													}
																													F_dlfree(m, v73)
																													mBase = m.M
																													v355 = v313
																													m.G0 = v14 + int32(160)
																													return v355
																												}
																											}
																										}
																									}
																								} else {
																									v285 = int32(0)
																									v287 = v14 + int32(16)
																									base.MemoryFill(m, v287, v285, int32(140))
																									v293 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v287)
																									mBase = m.M
																									v294 = m.ExcPending
																									if v294 != 0 {
																										return int32(0)
																									} else {
																										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 156, 4))) = int32(8913956)
																										v299 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v293, v14+int32(156))
																										mBase = m.M
																										v300 = m.ExcPending
																										if v300 != 0 {
																											v301 = int32(m.ExcTag)
																											v302 = int64(m.ExcVals[0])
																											m.ExcPending = 0
																											m.G0 = v14
																											F__ZN2ib4infoD2Ev(m, v293)
																											mBase = m.M
																											v306 = m.ExcPending
																											if v306 != 0 {
																											} else {
																												{
																													m.ExcTag = uint32(v301)
																													m.ExcVals[0] = uint64(v302)
																													m.ExcPending = 1
																												}
																											}
																											return int32(0)
																										} else {
																											F__ZN2ib4infoD2Ev(m, v293)
																											mBase = m.M
																											v309 = m.ExcPending
																											if v309 != 0 {
																												return int32(0)
																											} else {
																												v313 = v285
																												v317 = F__Z18os_file_close_funci(m, v30)
																												mBase = m.M
																												v318 = m.ExcPending
																												if v318 != 0 {
																													return int32(0)
																												} else {
																													if v76 == int32(0) {
																													} else {
																														v322 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																														if v322 == int32(0) {
																														} else {
																															v326 = F_malloc_usable_size(m, v76)
																															mBase = m.M
																															v329 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v326))
																														}
																													}
																													F_dlfree(m, v76)
																													mBase = m.M
																													if v19 == int32(0) {
																													} else {
																														v334 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																														if v334 == int32(0) {
																														} else {
																															v338 = F_malloc_usable_size(m, v19)
																															mBase = m.M
																															v341 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v338))
																														}
																													}
																													F_dlfree(m, v19)
																													mBase = m.M
																													if v73 == int32(0) {
																													} else {
																														v346 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
																														if v346 == int32(0) {
																														} else {
																															v350 = F_malloc_usable_size(m, v73)
																															mBase = m.M
																															v353 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v350))
																														}
																													}
																													F_dlfree(m, v73)
																													mBase = m.M
																													v355 = v313
																													m.G0 = v14 + int32(160)
																													return v355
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
		F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8822320), int32(8702013), int32(4469))
		mBase = m.M
		v251 = m.ExcPending
		if v251 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZL22fts_query_compare_rankPKvS0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 float32
	_ = v9
	var v10 float32
	_ = v10
	var v15 int64
	_ = v15
	var v16 int64
	_ = v16
	var v19 int32
	_ = v19
	v8 = int32(-1)
	v9 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v10 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.F32_lt(v9, v10) != 0 {
		v19 = v8
		return v19
	} else {
		if base.F32_ne(v9, v10) != 0 {
			return int32(1)
		} else {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			if base.Ui64(v15) < base.Ui64(v16) {
				v19 = v8
			} else {
				v19 = base.B2i32(base.Ui64(v16) < base.Ui64(v15))
			}
			return v19
		}
	}
}
func F__ZL22get_stmt_name_hash_keyPKvPmc(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 44, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v4
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 40, 4)))
	return v6
}
func F__ZL22lock_prdt_find_on_pagejPK11buf_block_tP9lock_prdtPK5trx_t(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v49 int32
	_ = v49
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v66 int32
	_ = v66
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v82 float64
	_ = v82
	var v83 int32
	_ = v83
	var v84 float64
	_ = v84
	var v86 float64
	_ = v86
	var v87 float64
	_ = v87
	var v89 float64
	_ = v89
	var v90 float64
	_ = v90
	var v92 float64
	_ = v92
	var v93 float64
	_ = v93
	var v97 int64
	_ = v97
	var v102 int32
	_ = v102
	var v108 int32
	_ = v108
	var v111 int64
	_ = v111
	var v122 int32
	_ = v122
	v5 = int32(0)
	if l0&int32(24576) != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if l0&int32(8192) != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	v19 = int32(168)
	goto L3
L3:
	;
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+int32(27585344))), 4, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 27585344, 4)))
	v31 = base.I32_rem_u_s(base.I32_wrap_i64(l1)+base.I32_wrap_i64(int64(base.Ui64(l1)>>(uint(int64(32))%64)))*int32(1048577), v30)
	v32 = int32(2)
	v36 = base.I32_div_u_s(v31, int32(15))
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22+v31<<(uint(v32)%32)+v36<<(uint(v32)%32)+int32(4))), 0, 4)))
	if v42 == int32(0) {
		v122 = v5
		goto L7
	} else {
		goto L8
	}
L4:
	;
	v18 = int32(176)
	goto L6
L5:
	;
	v18 = int32(184)
	goto L6
L6:
	;
	v19 = v18
	goto L3
L7:
	;
	return v122
L8:
	;
	v49 = v42
	goto L9
L9:
	;
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 40, 8)))
	if l1 != v55 {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v66 = v49
	goto L15
L11:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 16, 4)))
	if v57 != 0 {
		v49 = v57
		goto L9
	} else {
		goto L14
	}
L12:
	;
	goto L13
L13:
	;
	goto L10
L14:
	;
	v122 = v5
	goto L7
L15:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 4)))
	if v72 != l3 {
		goto L18
	} else {
		goto L19
	}
L16:
	;
	v122 = v66
	goto L7
L17:
	;
	goto L16
L18:
	;
	v97 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 40, 8)))
	v102 = v66
	goto L27
L19:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 56, 4)))
	if v74 != l0 {
		goto L18
	} else {
		goto L20
	}
L20:
	;
	if l0&int32(16384) != 0 {
		goto L17
	} else {
		goto L21
	}
L21:
	;
	v78 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66+int32(72))), 0, 2))))
	v79 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+int32(4))), 0, 2))))
	if v78 != v79 {
		goto L18
	} else {
		goto L22
	}
L22:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v82 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 0, 8)))
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 68, 4)))
	v84 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 0, 8)))
	if base.F64_ne(v82, v84) != 0 {
		goto L18
	} else {
		goto L23
	}
L23:
	;
	v86 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 8, 8)))
	v87 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 8, 8)))
	if base.F64_ne(v86, v87) != 0 {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v89 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 16, 8)))
	v90 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 16, 8)))
	if base.F64_ne(v89, v90) != 0 {
		goto L18
	} else {
		goto L25
	}
L25:
	;
	v92 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v81)), 24, 8)))
	v93 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 24, 8)))
	if base.F64_eq(v92, v93) != 0 {
		goto L17
	} else {
		goto L26
	}
L26:
	;
	goto L18
L27:
	;
	v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 16, 4)))
	if v108 == int32(0) {
		v122 = v5
		goto L7
	} else {
		goto L29
	}
L28:
	;
	v66 = v108
	goto L15
L29:
	;
	v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v108)), 40, 8)))
	if v97 != v111 {
		v102 = v108
		goto L27
	} else {
		goto L30
	}
L30:
	;
	goto L28
}
func F__ZL22print_key_cache_statusPKcP12st_key_cachePv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int64
	_ = v31
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	var v34 int64
	_ = v34
	var v35 int64
	_ = v35
	var v36 int64
	_ = v36
	var v37 int64
	_ = v37
	var v38 int64
	_ = v38
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v55 int64
	_ = v55
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v90 int32
	_ = v90
	v13 = m.G0
	v15 = v13 - int32(272)
	m.G0 = v15
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 1))))
	if v17 == int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = l0
		F_printf(m, int32(8935969), v15)
		mBase = m.M
		v25 = m.ExcPending
		if v25 != 0 {
			return int32(0)
		} else {
			m.G0 = v15 + int32(272)
			return int32(0)
		}
	} else {
		F_get_key_cache_statistics(m, l1, int32(0), v15-int32(-64))
		mBase = m.M
		v30 = m.ExcPending
		if v30 != 0 {
			return int32(0)
		} else {
			v31 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
			v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8)))
			v33 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
			v34 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8)))
			v35 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8)))
			v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 8)))
			v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 96, 8)))
			v38 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 128, 8)))
			v40 = v15 + int32(240)
			v42 = F_longlong10_to_str(m, v38, v40, int32(-10))
			mBase = m.M
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 136, 8)))
			v45 = v15 + int32(208)
			v47 = F_longlong10_to_str(m, v43, v45, int32(-10))
			mBase = m.M
			v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 112, 8)))
			v50 = v15 + int32(176)
			v52 = F_longlong10_to_str(m, v48, v50, int32(-10))
			mBase = m.M
			v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 120, 8)))
			v57 = v15 + int32(144)
			v59 = F_longlong10_to_str(m, v55, v57, int32(-10))
			mBase = m.M
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(60))), 0, 4))) = v57
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(56))), 0, 4))) = v50
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(52))), 0, 4))) = v45
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(48))), 0, 4))) = v40
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(44))), 0, 4))) = uint32(v37)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(40))), 0, 4))) = uint32(v36)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(36))), 0, 4))) = uint32(v35)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15+int32(32))), 0, 4))) = uint32(v34)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 28, 4))) = uint32(v33)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 24, 4))) = uint32(v32)
			*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v31)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = l0
			F_printf(m, int32(8951182), v15+int32(16))
			mBase = m.M
			v90 = m.ExcPending
			if v90 != 0 {
				return int32(0)
			} else {
				m.G0 = v15 + int32(272)
				return int32(0)
			}
		}
	}
}

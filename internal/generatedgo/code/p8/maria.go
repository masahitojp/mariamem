package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_free_maria_share(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v87 int32
	_ = v87
	var v92 int32
	_ = v92
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1538, 1))))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1444, 4)))
	if v4 != 0 {
		if v3 == int32(0) {
			v92 = F___pthread_mutex_unlock(m, l0+int32(1672))
			mBase = m.M
		} else {
		}
		return
	} else {
		v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1448, 4)))
		if v5 != 0 {
			if v3 == int32(0) {
				v92 = F___pthread_mutex_unlock(m, l0+int32(1672))
				mBase = m.M
			} else {
			}
			return
		} else {
			v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1528, 1))))
			if v6&int32(2) != 0 {
				if v3 == int32(0) {
					v92 = F___pthread_mutex_unlock(m, l0+int32(1672))
					mBase = m.M
				} else {
				}
				return
			} else {
				if v3 == int32(0) {
					v13 = F___pthread_mutex_unlock(m, l0+int32(1672))
					mBase = m.M
				} else {
				}
				F_ma_crypt_free(m, l0)
				mBase = m.M
				v15 = m.ExcPending
				if v15 != 0 {
					return
				} else {
					v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1428, 4)))
					F_my_free(m, v16)
					mBase = m.M
					v18 = m.ExcPending
					if v18 != 0 {
						return
					} else {
						v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1672))), 0, 4)))
						v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(1780))), 0, 4)))
						v36 = l0 + int32(1728)
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 4)))
						if v39 == int32(0) {
						} else {
							v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 12, 4)))
							if v42 == int32(0) {
							} else {
								v46 = l0 + int32(1740)
								for {
									v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
									v54 = base.AtomicRmwCmpxchg32(m, v46, int32(0), v50, v50|int32(-2147483648))
									if v50 != v54 {
										continue
									} else {
										break
									}
									break
								}
								v57 = l0 + int32(1736)
								for {
									v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v57)), 0, 4)))
									v65 = base.AtomicRmwCmpxchg32(m, v57, int32(0), v61, v61+int32(1))
									if v61 != v65 {
										continue
									} else {
										break
									}
									break
								}
								v67 = int32(2147483647)
								F___wasilibc_futex_wake_wasix(m, v57, v67)
								mBase = m.M
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
								if v69&v67 == int32(0) {
								} else {
									v75 = v69
									for {
										F___wait(m, v46, int32(0), v75)
										mBase = m.M
										v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4)))
										if v79&int32(2147483647) != 0 {
											v75 = v79
											continue
										} else {
											break
										}
										break
									}
								}
							}
						}
						F_my_free(m, l0)
						mBase = m.M
						v87 = m.ExcPending
						if v87 != 0 {
							return
						} else {
							return
						}
					}
				}
			}
		}
	}
}
func F_get_MARIA_HA_from_REDO_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int64
	_ = v22
	var v24 int32
	_ = v24
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v89 int64
	_ = v89
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v108 int32
	_ = v108
	var v113 int64
	_ = v113
	var v115 int64
	_ = v115
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	var v134 int64
	_ = v134
	var v138 int64
	_ = v138
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v163 int64
	_ = v163
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v167 int32
	_ = v167
	var v172 int32
	_ = v172
	var v173 int64
	_ = v173
	var v176 int64
	_ = v176
	var v179 int64
	_ = v179
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v185 int64
	_ = v185
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v195 int32
	_ = v195
	var v197 int32
	_ = v197
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v214 int32
	_ = v214
	var v219 int32
	_ = v219
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v225 int32
	_ = v225
	var v228 int32
	_ = v228
	var v231 int32
	_ = v231
	var v234 int32
	_ = v234
	var v237 int32
	_ = v237
	var v238 int32
	_ = v238
	var v241 int32
	_ = v241
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v254 int64
	_ = v254
	var v255 int64
	_ = v255
	var v259 int64
	_ = v259
	var v263 int32
	_ = v263
	var v268 int32
	_ = v268
	var v269 int64
	_ = v269
	var v273 int64
	_ = v273
	var v277 int32
	_ = v277
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	v2 = int32(0)
	v13 = m.G0
	v15 = v13 - int32(128)
	m.G0 = v15
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8963616, 0, 4)))
	if v18 == v20 {
		v163 = int64(0)
		v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
		v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
		v167 = v165 - int32(1)
		v172 = base.B2i32(base.Ui32(v167) < base.Ui32(int32(14))) & int32(base.Ui32(int32(14703))>>(uint(v167)%32))
		if v172 != 0 {
			v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 4))))
			v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
			v179 = v173 | v176<<(uint(int64(32))%64)
			v183 = F_longlong10_to_str(m, v179, v15+int32(96), int32(-10))
			mBase = m.M
			v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16003642, 1))))
			v185 = v179
			v186 = v184
		} else {
			v185 = v163
			v186 = v2
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v164
		v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
		F_tprint(m, v190, int32(8431119), v15+int32(48))
		mBase = m.M
		v195 = m.ExcPending
		if v195 != 0 {
			return int32(0)
		} else {
			v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
			v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v164<<(uint(int32(2))%32))), 0, 4)))
			if v201 == int32(0) {
				v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_tprint(m, v205, int32(8936410), int32(0))
				mBase = m.M
				v209 = m.ExcPending
				if v209 != 0 {
					return int32(0)
				} else {
					v295 = int32(0)
					m.G0 = v15 + int32(128)
					return v295
				}
			} else {
				v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
				v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v211
				v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_tprint(m, v214, int32(8908290), v15+int32(32))
				mBase = m.M
				v219 = m.ExcPending
				if v219 != 0 {
					return int32(0)
				} else {
					v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394372, 0, 4)))
					if v221 == int32(0) {
						v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
						v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
						if v254 <= v255 {
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
							v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
							v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_tprint(m, v263, int32(8661045), v15+int32(16))
							mBase = m.M
							v268 = m.ExcPending
							if v268 != 0 {
								return int32(0)
							} else {
								v295 = int32(0)
								m.G0 = v15 + int32(128)
								return v295
							}
						} else {
							v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
							if v254 <= v269 {
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
								v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
								v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v277, int32(8936447), v15)
								mBase = m.M
								v280 = m.ExcPending
								if v280 != 0 {
									return int32(0)
								} else {
									v295 = int32(0)
									m.G0 = v15 + int32(128)
									return v295
								}
							} else {
								if v172 != 0 {
									v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
									mBase = m.M
									v284 = m.ExcPending
									if v284 != 0 {
										return int32(0)
									} else {
										if v283 != 0 {
											v295 = int32(0)
											m.G0 = v15 + int32(128)
											return v295
										} else {
											v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v287, int32(8936391), int32(0))
											mBase = m.M
											v291 = m.ExcPending
											if v291 != 0 {
												return int32(0)
											} else {
												v293 = F__ma_writeinfo(m, v201, int32(1))
												mBase = m.M
												v294 = m.ExcPending
												if v294 != 0 {
													return int32(0)
												} else {
													v295 = v201
													m.G0 = v15 + int32(128)
													return v295
												}
											}
										}
									}
								} else {
									v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v287, int32(8936391), int32(0))
									mBase = m.M
									v291 = m.ExcPending
									if v291 != 0 {
										return int32(0)
									} else {
										v293 = F__ma_writeinfo(m, v201, int32(1))
										mBase = m.M
										v294 = m.ExcPending
										if v294 != 0 {
											return int32(0)
										} else {
											v295 = v201
											m.G0 = v15 + int32(128)
											return v295
										}
									}
								}
							}
						}
					} else {
						v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
						v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
						if v225 == int32(46) {
							v228 = int32(2)
							v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1, 1))))
							if v231 == int32(92) {
								v234 = v228
							} else {
								v234 = int32(0)
							}
							if v231 == int32(47) {
								v237 = v228
							} else {
								v237 = v234
							}
							v238 = v237
						} else {
							v238 = v2
						}
						v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1184, 4)))
						v243 = F_my_hash_search(m, int32(27394360), v238+v224, v241-v238)
						mBase = m.M
						v244 = m.ExcPending
						if v244 != 0 {
							return int32(0)
						} else {
							if v243 != 0 {
								v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
								if v254 <= v255 {
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
									v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v263, int32(8661045), v15+int32(16))
									mBase = m.M
									v268 = m.ExcPending
									if v268 != 0 {
										return int32(0)
									} else {
										v295 = int32(0)
										m.G0 = v15 + int32(128)
										return v295
									}
								} else {
									v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
									if v254 <= v269 {
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
										v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
										v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
										F_tprint(m, v277, int32(8936447), v15)
										mBase = m.M
										v280 = m.ExcPending
										if v280 != 0 {
											return int32(0)
										} else {
											v295 = int32(0)
											m.G0 = v15 + int32(128)
											return v295
										}
									} else {
										if v172 != 0 {
											v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
											mBase = m.M
											v284 = m.ExcPending
											if v284 != 0 {
												return int32(0)
											} else {
												if v283 != 0 {
													v295 = int32(0)
													m.G0 = v15 + int32(128)
													return v295
												} else {
													v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v287, int32(8936391), int32(0))
													mBase = m.M
													v291 = m.ExcPending
													if v291 != 0 {
														return int32(0)
													} else {
														v293 = F__ma_writeinfo(m, v201, int32(1))
														mBase = m.M
														v294 = m.ExcPending
														if v294 != 0 {
															return int32(0)
														} else {
															v295 = v201
															m.G0 = v15 + int32(128)
															return v295
														}
													}
												}
											}
										} else {
											v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v287, int32(8936391), int32(0))
											mBase = m.M
											v291 = m.ExcPending
											if v291 != 0 {
												return int32(0)
											} else {
												v293 = F__ma_writeinfo(m, v201, int32(1))
												mBase = m.M
												v294 = m.ExcPending
												if v294 != 0 {
													return int32(0)
												} else {
													v295 = v201
													m.G0 = v15 + int32(128)
													return v295
												}
											}
										}
									}
								}
							} else {
								v245 = int32(0)
								v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v247, int32(8934762), v245)
								mBase = m.M
								v251 = m.ExcPending
								if v251 != 0 {
									return int32(0)
								} else {
									v295 = v245
									m.G0 = v15 + int32(128)
									return v295
								}
							}
						}
					}
				}
			}
		}
	} else {
		v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394312, 0, 4)))
		if v24 == int32(0) {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 80, 4))) = int32(8410516)
			F_my_printf_error(m, int32(168), int32(8515278), int32(1024), v15+int32(80))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
				v42 = F_fprintf(m, v39, int32(8911791), int32(0))
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					v44 = F_fflush(m, v39)
					mBase = m.M
					v45 = m.ExcPending
					if v45 != 0 {
						return int32(0)
					} else {
						v47 = int32(1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394312, 0, 4))) = v47
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999216, 0, 1))) = uint8(v47)
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394432, 0, 4)))
						if v54 == int32(0) {
							v61 = int32(27392998)
							v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
							v66 = v62*int32(1048800) + int32(20051232)
							v67 = F___pthread_mutex_lock(m, v66)
							mBase = m.M
							v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
							if v69 != v62 {
								v72 = v66
								for {
									v74 = F___pthread_mutex_unlock(m, v72)
									mBase = m.M
									v75 = int32(27392998)
									v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
									v80 = v76*int32(1048800) + int32(20051232)
									v81 = F___pthread_mutex_lock(m, v80)
									mBase = m.M
									v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
									if v76 != v83 {
										v72 = v80
										continue
									} else {
										break
									}
									break
								}
							} else {
							}
							v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
							v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
							v94 = F___pthread_mutex_unlock(m, v91+int32(1048704))
							mBase = m.M
							*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27394440, 0, 4))) = uint32(v89)
							v99 = base.I32_wrap_i64(int64(base.Ui64(v89) >> (uint(int64(32)) % 64)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394432, 0, 4))) = v99
							v101 = v99
						} else {
							v101 = v54
						}
						v105 = base.I32_wrap_i64(int64(base.Ui64(v22) >> (uint(int64(32)) % 64)))
						if v105 == v101 {
							v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394440, 0, 4)))
							v127 = base.I64_extend_i32_u(v108 - base.I32_wrap_i64(v22))
						} else {
							v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27394440, 0, 4))))
							v115 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543024, 0, 4))))
							v127 = v113 + (v115 - v22&int64(4294967295) + v115*base.I64_extend_i32_u(v101+(v105^int32(-1))))
						}
						v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18543256, 0, 8)))
						if v129 == int64(-1) {
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18543256, 0, 8))) = v127
							v134 = v127
						} else {
							v134 = v129
						}
						v138 = base.I64_div_u_s((v134-v127)*int64(100), v134)
						v139 = base.I32_wrap_i64(v138)
						v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394436, 0, 4)))
						if base.Ui32(v139-v141) < base.Ui32(int32(10)) {
							v163 = v134
							v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
							v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
							v167 = v165 - int32(1)
							v172 = base.B2i32(base.Ui32(v167) < base.Ui32(int32(14))) & int32(base.Ui32(int32(14703))>>(uint(v167)%32))
							if v172 != 0 {
								v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 4))))
								v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
								v179 = v173 | v176<<(uint(int64(32))%64)
								v183 = F_longlong10_to_str(m, v179, v15+int32(96), int32(-10))
								mBase = m.M
								v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16003642, 1))))
								v185 = v179
								v186 = v184
							} else {
								v185 = v163
								v186 = v2
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v164
							v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_tprint(m, v190, int32(8431119), v15+int32(48))
							mBase = m.M
							v195 = m.ExcPending
							if v195 != 0 {
								return int32(0)
							} else {
								v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v164<<(uint(int32(2))%32))), 0, 4)))
								if v201 == int32(0) {
									v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v205, int32(8936410), int32(0))
									mBase = m.M
									v209 = m.ExcPending
									if v209 != 0 {
										return int32(0)
									} else {
										v295 = int32(0)
										m.G0 = v15 + int32(128)
										return v295
									}
								} else {
									v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v211
									v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v214, int32(8908290), v15+int32(32))
									mBase = m.M
									v219 = m.ExcPending
									if v219 != 0 {
										return int32(0)
									} else {
										v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394372, 0, 4)))
										if v221 == int32(0) {
											v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
											v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
											if v254 <= v255 {
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
												v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
												v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
												F_tprint(m, v263, int32(8661045), v15+int32(16))
												mBase = m.M
												v268 = m.ExcPending
												if v268 != 0 {
													return int32(0)
												} else {
													v295 = int32(0)
													m.G0 = v15 + int32(128)
													return v295
												}
											} else {
												v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
												if v254 <= v269 {
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
													v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
													v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v277, int32(8936447), v15)
													mBase = m.M
													v280 = m.ExcPending
													if v280 != 0 {
														return int32(0)
													} else {
														v295 = int32(0)
														m.G0 = v15 + int32(128)
														return v295
													}
												} else {
													if v172 != 0 {
														v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
														mBase = m.M
														v284 = m.ExcPending
														if v284 != 0 {
															return int32(0)
														} else {
															if v283 != 0 {
																v295 = int32(0)
																m.G0 = v15 + int32(128)
																return v295
															} else {
																v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																F_tprint(m, v287, int32(8936391), int32(0))
																mBase = m.M
																v291 = m.ExcPending
																if v291 != 0 {
																	return int32(0)
																} else {
																	v293 = F__ma_writeinfo(m, v201, int32(1))
																	mBase = m.M
																	v294 = m.ExcPending
																	if v294 != 0 {
																		return int32(0)
																	} else {
																		v295 = v201
																		m.G0 = v15 + int32(128)
																		return v295
																	}
																}
															}
														}
													} else {
														v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
														F_tprint(m, v287, int32(8936391), int32(0))
														mBase = m.M
														v291 = m.ExcPending
														if v291 != 0 {
															return int32(0)
														} else {
															v293 = F__ma_writeinfo(m, v201, int32(1))
															mBase = m.M
															v294 = m.ExcPending
															if v294 != 0 {
																return int32(0)
															} else {
																v295 = v201
																m.G0 = v15 + int32(128)
																return v295
															}
														}
													}
												}
											}
										} else {
											v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
											v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
											if v225 == int32(46) {
												v228 = int32(2)
												v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1, 1))))
												if v231 == int32(92) {
													v234 = v228
												} else {
													v234 = int32(0)
												}
												if v231 == int32(47) {
													v237 = v228
												} else {
													v237 = v234
												}
												v238 = v237
											} else {
												v238 = v2
											}
											v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1184, 4)))
											v243 = F_my_hash_search(m, int32(27394360), v238+v224, v241-v238)
											mBase = m.M
											v244 = m.ExcPending
											if v244 != 0 {
												return int32(0)
											} else {
												if v243 != 0 {
													v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
													if v254 <= v255 {
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
														v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
														v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
														F_tprint(m, v263, int32(8661045), v15+int32(16))
														mBase = m.M
														v268 = m.ExcPending
														if v268 != 0 {
															return int32(0)
														} else {
															v295 = int32(0)
															m.G0 = v15 + int32(128)
															return v295
														}
													} else {
														v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
														if v254 <= v269 {
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
															v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
															v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
															F_tprint(m, v277, int32(8936447), v15)
															mBase = m.M
															v280 = m.ExcPending
															if v280 != 0 {
																return int32(0)
															} else {
																v295 = int32(0)
																m.G0 = v15 + int32(128)
																return v295
															}
														} else {
															if v172 != 0 {
																v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
																mBase = m.M
																v284 = m.ExcPending
																if v284 != 0 {
																	return int32(0)
																} else {
																	if v283 != 0 {
																		v295 = int32(0)
																		m.G0 = v15 + int32(128)
																		return v295
																	} else {
																		v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																		F_tprint(m, v287, int32(8936391), int32(0))
																		mBase = m.M
																		v291 = m.ExcPending
																		if v291 != 0 {
																			return int32(0)
																		} else {
																			v293 = F__ma_writeinfo(m, v201, int32(1))
																			mBase = m.M
																			v294 = m.ExcPending
																			if v294 != 0 {
																				return int32(0)
																			} else {
																				v295 = v201
																				m.G0 = v15 + int32(128)
																				return v295
																			}
																		}
																	}
																}
															} else {
																v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																F_tprint(m, v287, int32(8936391), int32(0))
																mBase = m.M
																v291 = m.ExcPending
																if v291 != 0 {
																	return int32(0)
																} else {
																	v293 = F__ma_writeinfo(m, v201, int32(1))
																	mBase = m.M
																	v294 = m.ExcPending
																	if v294 != 0 {
																		return int32(0)
																	} else {
																		v295 = v201
																		m.G0 = v15 + int32(128)
																		return v295
																	}
																}
															}
														}
													}
												} else {
													v245 = int32(0)
													v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v247, int32(8934762), v245)
													mBase = m.M
													v251 = m.ExcPending
													if v251 != 0 {
														return int32(0)
													} else {
														v295 = v245
														m.G0 = v15 + int32(128)
														return v295
													}
												}
											}
										}
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394436, 0, 4))) = v139
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v139
							v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
							v153 = F_fprintf(m, v149, int32(8911778), v15-int32(-64))
							mBase = m.M
							v154 = m.ExcPending
							if v154 != 0 {
								return int32(0)
							} else {
								v155 = F_fflush(m, v149)
								mBase = m.M
								v156 = m.ExcPending
								if v156 != 0 {
									return int32(0)
								} else {
									v158 = int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999216, 0, 1))) = uint8(v158)
									v163 = v134
									v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
									v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
									v167 = v165 - int32(1)
									v172 = base.B2i32(base.Ui32(v167) < base.Ui32(int32(14))) & int32(base.Ui32(int32(14703))>>(uint(v167)%32))
									if v172 != 0 {
										v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 4))))
										v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
										v179 = v173 | v176<<(uint(int64(32))%64)
										v183 = F_longlong10_to_str(m, v179, v15+int32(96), int32(-10))
										mBase = m.M
										v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16003642, 1))))
										v185 = v179
										v186 = v184
									} else {
										v185 = v163
										v186 = v2
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v164
									v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v190, int32(8431119), v15+int32(48))
									mBase = m.M
									v195 = m.ExcPending
									if v195 != 0 {
										return int32(0)
									} else {
										v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v164<<(uint(int32(2))%32))), 0, 4)))
										if v201 == int32(0) {
											v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v205, int32(8936410), int32(0))
											mBase = m.M
											v209 = m.ExcPending
											if v209 != 0 {
												return int32(0)
											} else {
												v295 = int32(0)
												m.G0 = v15 + int32(128)
												return v295
											}
										} else {
											v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
											v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v211
											v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v214, int32(8908290), v15+int32(32))
											mBase = m.M
											v219 = m.ExcPending
											if v219 != 0 {
												return int32(0)
											} else {
												v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394372, 0, 4)))
												if v221 == int32(0) {
													v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
													v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
													if v254 <= v255 {
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
														v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
														v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
														F_tprint(m, v263, int32(8661045), v15+int32(16))
														mBase = m.M
														v268 = m.ExcPending
														if v268 != 0 {
															return int32(0)
														} else {
															v295 = int32(0)
															m.G0 = v15 + int32(128)
															return v295
														}
													} else {
														v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
														if v254 <= v269 {
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
															v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
															*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
															v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
															F_tprint(m, v277, int32(8936447), v15)
															mBase = m.M
															v280 = m.ExcPending
															if v280 != 0 {
																return int32(0)
															} else {
																v295 = int32(0)
																m.G0 = v15 + int32(128)
																return v295
															}
														} else {
															if v172 != 0 {
																v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
																mBase = m.M
																v284 = m.ExcPending
																if v284 != 0 {
																	return int32(0)
																} else {
																	if v283 != 0 {
																		v295 = int32(0)
																		m.G0 = v15 + int32(128)
																		return v295
																	} else {
																		v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																		F_tprint(m, v287, int32(8936391), int32(0))
																		mBase = m.M
																		v291 = m.ExcPending
																		if v291 != 0 {
																			return int32(0)
																		} else {
																			v293 = F__ma_writeinfo(m, v201, int32(1))
																			mBase = m.M
																			v294 = m.ExcPending
																			if v294 != 0 {
																				return int32(0)
																			} else {
																				v295 = v201
																				m.G0 = v15 + int32(128)
																				return v295
																			}
																		}
																	}
																}
															} else {
																v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																F_tprint(m, v287, int32(8936391), int32(0))
																mBase = m.M
																v291 = m.ExcPending
																if v291 != 0 {
																	return int32(0)
																} else {
																	v293 = F__ma_writeinfo(m, v201, int32(1))
																	mBase = m.M
																	v294 = m.ExcPending
																	if v294 != 0 {
																		return int32(0)
																	} else {
																		v295 = v201
																		m.G0 = v15 + int32(128)
																		return v295
																	}
																}
															}
														}
													}
												} else {
													v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
													v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
													if v225 == int32(46) {
														v228 = int32(2)
														v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1, 1))))
														if v231 == int32(92) {
															v234 = v228
														} else {
															v234 = int32(0)
														}
														if v231 == int32(47) {
															v237 = v228
														} else {
															v237 = v234
														}
														v238 = v237
													} else {
														v238 = v2
													}
													v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1184, 4)))
													v243 = F_my_hash_search(m, int32(27394360), v238+v224, v241-v238)
													mBase = m.M
													v244 = m.ExcPending
													if v244 != 0 {
														return int32(0)
													} else {
														if v243 != 0 {
															v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
															v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
															if v254 <= v255 {
																*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
																v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
																*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
																v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																F_tprint(m, v263, int32(8661045), v15+int32(16))
																mBase = m.M
																v268 = m.ExcPending
																if v268 != 0 {
																	return int32(0)
																} else {
																	v295 = int32(0)
																	m.G0 = v15 + int32(128)
																	return v295
																}
															} else {
																v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
																if v254 <= v269 {
																	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
																	v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
																	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
																	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																	F_tprint(m, v277, int32(8936447), v15)
																	mBase = m.M
																	v280 = m.ExcPending
																	if v280 != 0 {
																		return int32(0)
																	} else {
																		v295 = int32(0)
																		m.G0 = v15 + int32(128)
																		return v295
																	}
																} else {
																	if v172 != 0 {
																		v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
																		mBase = m.M
																		v284 = m.ExcPending
																		if v284 != 0 {
																			return int32(0)
																		} else {
																			if v283 != 0 {
																				v295 = int32(0)
																				m.G0 = v15 + int32(128)
																				return v295
																			} else {
																				v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																				F_tprint(m, v287, int32(8936391), int32(0))
																				mBase = m.M
																				v291 = m.ExcPending
																				if v291 != 0 {
																					return int32(0)
																				} else {
																					v293 = F__ma_writeinfo(m, v201, int32(1))
																					mBase = m.M
																					v294 = m.ExcPending
																					if v294 != 0 {
																						return int32(0)
																					} else {
																						v295 = v201
																						m.G0 = v15 + int32(128)
																						return v295
																					}
																				}
																			}
																		}
																	} else {
																		v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																		F_tprint(m, v287, int32(8936391), int32(0))
																		mBase = m.M
																		v291 = m.ExcPending
																		if v291 != 0 {
																			return int32(0)
																		} else {
																			v293 = F__ma_writeinfo(m, v201, int32(1))
																			mBase = m.M
																			v294 = m.ExcPending
																			if v294 != 0 {
																				return int32(0)
																			} else {
																				v295 = v201
																				m.G0 = v15 + int32(128)
																				return v295
																			}
																		}
																	}
																}
															}
														} else {
															v245 = int32(0)
															v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
															F_tprint(m, v247, int32(8934762), v245)
															mBase = m.M
															v251 = m.ExcPending
															if v251 != 0 {
																return int32(0)
															} else {
																v295 = v245
																m.G0 = v15 + int32(128)
																return v295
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
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394432, 0, 4)))
			if v54 == int32(0) {
				v61 = int32(27392998)
				v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
				v66 = v62*int32(1048800) + int32(20051232)
				v67 = F___pthread_mutex_lock(m, v66)
				mBase = m.M
				v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
				if v69 != v62 {
					v72 = v66
					for {
						v74 = F___pthread_mutex_unlock(m, v72)
						mBase = m.M
						v75 = int32(27392998)
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
						v80 = v76*int32(1048800) + int32(20051232)
						v81 = F___pthread_mutex_lock(m, v80)
						mBase = m.M
						v83 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27392998, 0, 1))))
						if v76 != v83 {
							v72 = v80
							continue
						} else {
							break
						}
						break
					}
				} else {
				}
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 27392960, 0, 8)))
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27392988, 0, 4)))
				v94 = F___pthread_mutex_unlock(m, v91+int32(1048704))
				mBase = m.M
				*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27394440, 0, 4))) = uint32(v89)
				v99 = base.I32_wrap_i64(int64(base.Ui64(v89) >> (uint(int64(32)) % 64)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394432, 0, 4))) = v99
				v101 = v99
			} else {
				v101 = v54
			}
			v105 = base.I32_wrap_i64(int64(base.Ui64(v22) >> (uint(int64(32)) % 64)))
			if v105 == v101 {
				v108 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394440, 0, 4)))
				v127 = base.I64_extend_i32_u(v108 - base.I32_wrap_i64(v22))
			} else {
				v113 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 27394440, 0, 4))))
				v115 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, 18543024, 0, 4))))
				v127 = v113 + (v115 - v22&int64(4294967295) + v115*base.I64_extend_i32_u(v101+(v105^int32(-1))))
			}
			v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18543256, 0, 8)))
			if v129 == int64(-1) {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18543256, 0, 8))) = v127
				v134 = v127
			} else {
				v134 = v129
			}
			v138 = base.I64_div_u_s((v134-v127)*int64(100), v134)
			v139 = base.I32_wrap_i64(v138)
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394436, 0, 4)))
			if base.Ui32(v139-v141) < base.Ui32(int32(10)) {
				v163 = v134
				v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
				v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
				v167 = v165 - int32(1)
				v172 = base.B2i32(base.Ui32(v167) < base.Ui32(int32(14))) & int32(base.Ui32(int32(14703))>>(uint(v167)%32))
				if v172 != 0 {
					v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 4))))
					v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
					v179 = v173 | v176<<(uint(int64(32))%64)
					v183 = F_longlong10_to_str(m, v179, v15+int32(96), int32(-10))
					mBase = m.M
					v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16003642, 1))))
					v185 = v179
					v186 = v184
				} else {
					v185 = v163
					v186 = v2
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v164
				v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
				F_tprint(m, v190, int32(8431119), v15+int32(48))
				mBase = m.M
				v195 = m.ExcPending
				if v195 != 0 {
					return int32(0)
				} else {
					v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
					v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v164<<(uint(int32(2))%32))), 0, 4)))
					if v201 == int32(0) {
						v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
						F_tprint(m, v205, int32(8936410), int32(0))
						mBase = m.M
						v209 = m.ExcPending
						if v209 != 0 {
							return int32(0)
						} else {
							v295 = int32(0)
							m.G0 = v15 + int32(128)
							return v295
						}
					} else {
						v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
						v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v211
						v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
						F_tprint(m, v214, int32(8908290), v15+int32(32))
						mBase = m.M
						v219 = m.ExcPending
						if v219 != 0 {
							return int32(0)
						} else {
							v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394372, 0, 4)))
							if v221 == int32(0) {
								v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
								v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
								if v254 <= v255 {
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
									v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
									*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
									v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									F_tprint(m, v263, int32(8661045), v15+int32(16))
									mBase = m.M
									v268 = m.ExcPending
									if v268 != 0 {
										return int32(0)
									} else {
										v295 = int32(0)
										m.G0 = v15 + int32(128)
										return v295
									}
								} else {
									v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
									if v254 <= v269 {
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
										v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
										v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
										F_tprint(m, v277, int32(8936447), v15)
										mBase = m.M
										v280 = m.ExcPending
										if v280 != 0 {
											return int32(0)
										} else {
											v295 = int32(0)
											m.G0 = v15 + int32(128)
											return v295
										}
									} else {
										if v172 != 0 {
											v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
											mBase = m.M
											v284 = m.ExcPending
											if v284 != 0 {
												return int32(0)
											} else {
												if v283 != 0 {
													v295 = int32(0)
													m.G0 = v15 + int32(128)
													return v295
												} else {
													v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v287, int32(8936391), int32(0))
													mBase = m.M
													v291 = m.ExcPending
													if v291 != 0 {
														return int32(0)
													} else {
														v293 = F__ma_writeinfo(m, v201, int32(1))
														mBase = m.M
														v294 = m.ExcPending
														if v294 != 0 {
															return int32(0)
														} else {
															v295 = v201
															m.G0 = v15 + int32(128)
															return v295
														}
													}
												}
											}
										} else {
											v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v287, int32(8936391), int32(0))
											mBase = m.M
											v291 = m.ExcPending
											if v291 != 0 {
												return int32(0)
											} else {
												v293 = F__ma_writeinfo(m, v201, int32(1))
												mBase = m.M
												v294 = m.ExcPending
												if v294 != 0 {
													return int32(0)
												} else {
													v295 = v201
													m.G0 = v15 + int32(128)
													return v295
												}
											}
										}
									}
								}
							} else {
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
								v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
								if v225 == int32(46) {
									v228 = int32(2)
									v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1, 1))))
									if v231 == int32(92) {
										v234 = v228
									} else {
										v234 = int32(0)
									}
									if v231 == int32(47) {
										v237 = v228
									} else {
										v237 = v234
									}
									v238 = v237
								} else {
									v238 = v2
								}
								v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1184, 4)))
								v243 = F_my_hash_search(m, int32(27394360), v238+v224, v241-v238)
								mBase = m.M
								v244 = m.ExcPending
								if v244 != 0 {
									return int32(0)
								} else {
									if v243 != 0 {
										v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
										if v254 <= v255 {
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
											v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v263, int32(8661045), v15+int32(16))
											mBase = m.M
											v268 = m.ExcPending
											if v268 != 0 {
												return int32(0)
											} else {
												v295 = int32(0)
												m.G0 = v15 + int32(128)
												return v295
											}
										} else {
											v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
											if v254 <= v269 {
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
												v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
												v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
												F_tprint(m, v277, int32(8936447), v15)
												mBase = m.M
												v280 = m.ExcPending
												if v280 != 0 {
													return int32(0)
												} else {
													v295 = int32(0)
													m.G0 = v15 + int32(128)
													return v295
												}
											} else {
												if v172 != 0 {
													v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														return int32(0)
													} else {
														if v283 != 0 {
															v295 = int32(0)
															m.G0 = v15 + int32(128)
															return v295
														} else {
															v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
															F_tprint(m, v287, int32(8936391), int32(0))
															mBase = m.M
															v291 = m.ExcPending
															if v291 != 0 {
																return int32(0)
															} else {
																v293 = F__ma_writeinfo(m, v201, int32(1))
																mBase = m.M
																v294 = m.ExcPending
																if v294 != 0 {
																	return int32(0)
																} else {
																	v295 = v201
																	m.G0 = v15 + int32(128)
																	return v295
																}
															}
														}
													}
												} else {
													v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v287, int32(8936391), int32(0))
													mBase = m.M
													v291 = m.ExcPending
													if v291 != 0 {
														return int32(0)
													} else {
														v293 = F__ma_writeinfo(m, v201, int32(1))
														mBase = m.M
														v294 = m.ExcPending
														if v294 != 0 {
															return int32(0)
														} else {
															v295 = v201
															m.G0 = v15 + int32(128)
															return v295
														}
													}
												}
											}
										}
									} else {
										v245 = int32(0)
										v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
										F_tprint(m, v247, int32(8934762), v245)
										mBase = m.M
										v251 = m.ExcPending
										if v251 != 0 {
											return int32(0)
										} else {
											v295 = v245
											m.G0 = v15 + int32(128)
											return v295
										}
									}
								}
							}
						}
					}
				}
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394436, 0, 4))) = v139
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 64, 4))) = v139
				v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8952688, 0, 4)))
				v153 = F_fprintf(m, v149, int32(8911778), v15-int32(-64))
				mBase = m.M
				v154 = m.ExcPending
				if v154 != 0 {
					return int32(0)
				} else {
					v155 = F_fflush(m, v149)
					mBase = m.M
					v156 = m.ExcPending
					if v156 != 0 {
						return int32(0)
					} else {
						v158 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18999216, 0, 1))) = uint8(v158)
						v163 = v134
						v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 2))))
						v165 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1052, 4)))
						v167 = v165 - int32(1)
						v172 = base.B2i32(base.Ui32(v167) < base.Ui32(int32(14))) & int32(base.Ui32(int32(14703))>>(uint(v167)%32))
						if v172 != 0 {
							v173 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 22, 4))))
							v176 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(26))), 0, 1))))
							v179 = v173 | v176<<(uint(int64(32))%64)
							v183 = F_longlong10_to_str(m, v179, v15+int32(96), int32(-10))
							mBase = m.M
							v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 16003642, 1))))
							v185 = v179
							v186 = v184
						} else {
							v185 = v163
							v186 = v2
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 48, 4))) = v164
						v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
						F_tprint(m, v190, int32(8431119), v15+int32(48))
						mBase = m.M
						v195 = m.ExcPending
						if v195 != 0 {
							return int32(0)
						} else {
							v197 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
							v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v197+v164<<(uint(int32(2))%32))), 0, 4)))
							if v201 == int32(0) {
								v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v205, int32(8936410), int32(0))
								mBase = m.M
								v209 = m.ExcPending
								if v209 != 0 {
									return int32(0)
								} else {
									v295 = int32(0)
									m.G0 = v15 + int32(128)
									return v295
								}
							} else {
								v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 0, 4)))
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 32, 4))) = v211
								v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v214, int32(8908290), v15+int32(32))
								mBase = m.M
								v219 = m.ExcPending
								if v219 != 0 {
									return int32(0)
								} else {
									v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394372, 0, 4)))
									if v221 == int32(0) {
										v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
										v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
										if v254 <= v255 {
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
											v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
											*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
											v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											F_tprint(m, v263, int32(8661045), v15+int32(16))
											mBase = m.M
											v268 = m.ExcPending
											if v268 != 0 {
												return int32(0)
											} else {
												v295 = int32(0)
												m.G0 = v15 + int32(128)
												return v295
											}
										} else {
											v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
											if v254 <= v269 {
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
												v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
												*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
												v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
												F_tprint(m, v277, int32(8936447), v15)
												mBase = m.M
												v280 = m.ExcPending
												if v280 != 0 {
													return int32(0)
												} else {
													v295 = int32(0)
													m.G0 = v15 + int32(128)
													return v295
												}
											} else {
												if v172 != 0 {
													v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
													mBase = m.M
													v284 = m.ExcPending
													if v284 != 0 {
														return int32(0)
													} else {
														if v283 != 0 {
															v295 = int32(0)
															m.G0 = v15 + int32(128)
															return v295
														} else {
															v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
															F_tprint(m, v287, int32(8936391), int32(0))
															mBase = m.M
															v291 = m.ExcPending
															if v291 != 0 {
																return int32(0)
															} else {
																v293 = F__ma_writeinfo(m, v201, int32(1))
																mBase = m.M
																v294 = m.ExcPending
																if v294 != 0 {
																	return int32(0)
																} else {
																	v295 = v201
																	m.G0 = v15 + int32(128)
																	return v295
																}
															}
														}
													}
												} else {
													v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v287, int32(8936391), int32(0))
													mBase = m.M
													v291 = m.ExcPending
													if v291 != 0 {
														return int32(0)
													} else {
														v293 = F__ma_writeinfo(m, v201, int32(1))
														mBase = m.M
														v294 = m.ExcPending
														if v294 != 0 {
															return int32(0)
														} else {
															v295 = v201
															m.G0 = v15 + int32(128)
															return v295
														}
													}
												}
											}
										}
									} else {
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1180, 4)))
										v225 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 0, 1))))
										if v225 == int32(46) {
											v228 = int32(2)
											v231 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v224)), 1, 1))))
											if v231 == int32(92) {
												v234 = v228
											} else {
												v234 = int32(0)
											}
											if v231 == int32(47) {
												v237 = v228
											} else {
												v237 = v234
											}
											v238 = v237
										} else {
											v238 = v2
										}
										v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 1184, 4)))
										v243 = F_my_hash_search(m, int32(27394360), v238+v224, v241-v238)
										mBase = m.M
										v244 = m.ExcPending
										if v244 != 0 {
											return int32(0)
										} else {
											if v243 != 0 {
												v254 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
												v255 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 2120, 8)))
												if v254 <= v255 {
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 20, 4))) = uint32(v255)
													v259 = int64(base.Ui64(v255) >> (uint(int64(32)) % 64))
													*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 16, 4))) = uint32(v259)
													v263 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
													F_tprint(m, v263, int32(8661045), v15+int32(16))
													mBase = m.M
													v268 = m.ExcPending
													if v268 != 0 {
														return int32(0)
													} else {
														v295 = int32(0)
														m.G0 = v15 + int32(128)
														return v295
													}
												} else {
													v269 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 360, 8)))
													if v254 <= v269 {
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 4, 4))) = uint32(v269)
														v273 = int64(base.Ui64(v269) >> (uint(int64(32)) % 64))
														*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = uint32(v273)
														v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
														F_tprint(m, v277, int32(8936447), v15)
														mBase = m.M
														v280 = m.ExcPending
														if v280 != 0 {
															return int32(0)
														} else {
															v295 = int32(0)
															m.G0 = v15 + int32(128)
															return v295
														}
													} else {
														if v172 != 0 {
															v283 = F__ma_redo_not_needed_for_page(m, v164, v254, v185, base.I32_extend8_s(v186))
															mBase = m.M
															v284 = m.ExcPending
															if v284 != 0 {
																return int32(0)
															} else {
																if v283 != 0 {
																	v295 = int32(0)
																	m.G0 = v15 + int32(128)
																	return v295
																} else {
																	v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
																	F_tprint(m, v287, int32(8936391), int32(0))
																	mBase = m.M
																	v291 = m.ExcPending
																	if v291 != 0 {
																		return int32(0)
																	} else {
																		v293 = F__ma_writeinfo(m, v201, int32(1))
																		mBase = m.M
																		v294 = m.ExcPending
																		if v294 != 0 {
																			return int32(0)
																		} else {
																			v295 = v201
																			m.G0 = v15 + int32(128)
																			return v295
																		}
																	}
																}
															}
														} else {
															v287 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
															F_tprint(m, v287, int32(8936391), int32(0))
															mBase = m.M
															v291 = m.ExcPending
															if v291 != 0 {
																return int32(0)
															} else {
																v293 = F__ma_writeinfo(m, v201, int32(1))
																mBase = m.M
																v294 = m.ExcPending
																if v294 != 0 {
																	return int32(0)
																} else {
																	v295 = v201
																	m.G0 = v15 + int32(128)
																	return v295
																}
															}
														}
													}
												}
											} else {
												v245 = int32(0)
												v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
												F_tprint(m, v247, int32(8934762), v245)
												mBase = m.M
												v251 = m.ExcPending
												if v251 != 0 {
													return int32(0)
												} else {
													v295 = v245
													m.G0 = v15 + int32(128)
													return v295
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
func F_get_MARIA_HA_from_UNDO_record(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v79 int32
	_ = v79
	var v82 int64
	_ = v82
	var v83 int64
	_ = v83
	var v87 int64
	_ = v87
	var v91 int32
	_ = v91
	var v96 int32
	_ = v96
	var v98 int32
	_ = v98
	var v101 int64
	_ = v101
	var v105 int64
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	v2 = int32(0)
	v9 = m.G0
	v11 = v9 + int32(-64)
	m.G0 = v11
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 2))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 48, 4))) = v13
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
	F_tprint(m, v16, int32(8431119), v9+int32(-16))
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		return int32(0)
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394308, 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+v13<<(uint(int32(2))%32))), 0, 4)))
		if v29 == int32(0) {
			v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
			F_tprint(m, v33, int32(8936410), int32(0))
			mBase = m.M
			v37 = m.ExcPending
			if v37 != 0 {
				return int32(0)
			} else {
				v129 = v2
				m.G0 = v11 - int32(-64)
				return v129
			}
		} else {
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 4)))
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1180, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 32, 4))) = v39
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
			F_tprint(m, v42, int32(8908290), v9+int32(-32))
			mBase = m.M
			v47 = m.ExcPending
			if v47 != 0 {
				return int32(0)
			} else {
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27394372, 0, 4)))
				if v49 == int32(0) {
					v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
					v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2120, 8)))
					if v82 <= v83 {
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = uint32(v83)
						v87 = int64(base.Ui64(v83) >> (uint(int64(32)) % 64))
						*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = uint32(v87)
						v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
						F_tprint(m, v91, int32(8661045), v9+int32(-48))
						mBase = m.M
						v96 = m.ExcPending
						if v96 != 0 {
							return int32(0)
						} else {
							v129 = int32(0)
							m.G0 = v11 - int32(-64)
							return v129
						}
					} else {
						v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394344, 0, 1))))
						if v98 == int32(0) {
							v115 = F__ma_writeinfo(m, v29, int32(1))
							mBase = m.M
							v116 = m.ExcPending
							if v116 != 0 {
								return int32(0)
							} else {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394344, 0, 1))))
								if v120 != 0 {
									F_tprint(m, v118, int32(8934781), int32(0))
									mBase = m.M
									v124 = m.ExcPending
									if v124 != 0 {
										return int32(0)
									} else {
										v129 = v29
										m.G0 = v11 - int32(-64)
										return v129
									}
								} else {
									F_tprint(m, v118, int32(8936391), int32(0))
									mBase = m.M
									v128 = m.ExcPending
									if v128 != 0 {
										return int32(0)
									} else {
										v129 = v29
										m.G0 = v11 - int32(-64)
										return v129
									}
								}
							}
						} else {
							v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 360, 8)))
							if v101 < v82 {
								v115 = F__ma_writeinfo(m, v29, int32(1))
								mBase = m.M
								v116 = m.ExcPending
								if v116 != 0 {
									return int32(0)
								} else {
									v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
									v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394344, 0, 1))))
									if v120 != 0 {
										F_tprint(m, v118, int32(8934781), int32(0))
										mBase = m.M
										v124 = m.ExcPending
										if v124 != 0 {
											return int32(0)
										} else {
											v129 = v29
											m.G0 = v11 - int32(-64)
											return v129
										}
									} else {
										F_tprint(m, v118, int32(8936391), int32(0))
										mBase = m.M
										v128 = m.ExcPending
										if v128 != 0 {
											return int32(0)
										} else {
											v129 = v29
											m.G0 = v11 - int32(-64)
											return v129
										}
									}
								}
							} else {
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v101)
								v105 = int64(base.Ui64(v101) >> (uint(int64(32)) % 64))
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = uint32(v105)
								v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v109, int32(8936447), v11)
								mBase = m.M
								v112 = m.ExcPending
								if v112 != 0 {
									return int32(0)
								} else {
									v129 = int32(0)
									m.G0 = v11 - int32(-64)
									return v129
								}
							}
						}
					}
				} else {
					v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1180, 4)))
					v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 1))))
					if v53 == int32(46) {
						v56 = int32(2)
						v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 1, 1))))
						if v59 == int32(92) {
							v62 = v56
						} else {
							v62 = int32(0)
						}
						if v59 == int32(47) {
							v65 = v56
						} else {
							v65 = v62
						}
						v66 = v65
					} else {
						v66 = v2
					}
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1184, 4)))
					v71 = F_my_hash_search(m, int32(27394360), v66+v52, v69-v66)
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v71 != 0 {
							v82 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
							v83 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 2120, 8)))
							if v82 <= v83 {
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = uint32(v83)
								v87 = int64(base.Ui64(v83) >> (uint(int64(32)) % 64))
								*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = uint32(v87)
								v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
								F_tprint(m, v91, int32(8661045), v9+int32(-48))
								mBase = m.M
								v96 = m.ExcPending
								if v96 != 0 {
									return int32(0)
								} else {
									v129 = int32(0)
									m.G0 = v11 - int32(-64)
									return v129
								}
							} else {
								v98 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394344, 0, 1))))
								if v98 == int32(0) {
									v115 = F__ma_writeinfo(m, v29, int32(1))
									mBase = m.M
									v116 = m.ExcPending
									if v116 != 0 {
										return int32(0)
									} else {
										v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
										v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394344, 0, 1))))
										if v120 != 0 {
											F_tprint(m, v118, int32(8934781), int32(0))
											mBase = m.M
											v124 = m.ExcPending
											if v124 != 0 {
												return int32(0)
											} else {
												v129 = v29
												m.G0 = v11 - int32(-64)
												return v129
											}
										} else {
											F_tprint(m, v118, int32(8936391), int32(0))
											mBase = m.M
											v128 = m.ExcPending
											if v128 != 0 {
												return int32(0)
											} else {
												v129 = v29
												m.G0 = v11 - int32(-64)
												return v129
											}
										}
									}
								} else {
									v101 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 360, 8)))
									if v101 < v82 {
										v115 = F__ma_writeinfo(m, v29, int32(1))
										mBase = m.M
										v116 = m.ExcPending
										if v116 != 0 {
											return int32(0)
										} else {
											v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
											v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 27394344, 0, 1))))
											if v120 != 0 {
												F_tprint(m, v118, int32(8934781), int32(0))
												mBase = m.M
												v124 = m.ExcPending
												if v124 != 0 {
													return int32(0)
												} else {
													v129 = v29
													m.G0 = v11 - int32(-64)
													return v129
												}
											} else {
												F_tprint(m, v118, int32(8936391), int32(0))
												mBase = m.M
												v128 = m.ExcPending
												if v128 != 0 {
													return int32(0)
												} else {
													v129 = v29
													m.G0 = v11 - int32(-64)
													return v129
												}
											}
										}
									} else {
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4))) = uint32(v101)
										v105 = int64(base.Ui64(v101) >> (uint(int64(32)) % 64))
										*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = uint32(v105)
										v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
										F_tprint(m, v109, int32(8936447), v11)
										mBase = m.M
										v112 = m.ExcPending
										if v112 != 0 {
											return int32(0)
										} else {
											v129 = int32(0)
											m.G0 = v11 - int32(-64)
											return v129
										}
									}
								}
							}
						} else {
							v73 = int32(0)
							v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18999284, 0, 4)))
							F_tprint(m, v75, int32(8934762), v73)
							mBase = m.M
							v79 = m.ExcPending
							if v79 != 0 {
								return int32(0)
							} else {
								v129 = v73
								m.G0 = v11 - int32(-64)
								return v129
							}
						}
					}
				}
			}
		}
	}
}
func F_maria_enable_indexes(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	var v6 int32
	_ = v6
	var v9 int64
	_ = v9
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v13 int64
	_ = v13
	var v19 int32
	_ = v19
	var v22 int64
	_ = v22
	var v24 int64
	_ = v24
	var v30 int64
	_ = v30
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 64, 8)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1480, 4)))
	if v6 == int32(3) {
		v9 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 1464, 4))))
		v10 = v9
	} else {
		v10 = int64(0)
	}
	if v5 == v10 {
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 56, 8)))
		v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 784, 8)))
		if v12 == v13 {
			v22 = int64(-1)
			v24 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 892, 4))))
			if base.Ui64(int64(64)) <= base.Ui64(v24) {
				v30 = v22
			} else {
				v30 = v22<<(uint(v24)%64) ^ v22
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 288, 8))) = v30
			return int32(0)
		} else {
			F__ma_set_fatal_error(m, l0, int32(126))
			mBase = m.M
			v19 = m.ExcPending
			if v19 != 0 {
				return int32(0)
			} else {
				return int32(126)
			}
		}
	} else {
		F__ma_set_fatal_error(m, l0, int32(126))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return int32(126)
		}
	}
}
func F_maria_extra(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v14 int64
	_ = v14
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v82 int64
	_ = v82
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v87 int64
	_ = v87
	var v91 int32
	_ = v91
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int64
	_ = v113
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v123 int32
	_ = v123
	var v124 int64
	_ = v124
	var v125 int32
	_ = v125
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v139 int32
	_ = v139
	var v140 int64
	_ = v140
	var v142 int32
	_ = v142
	var v144 int32
	_ = v144
	var v147 int32
	_ = v147
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int64
	_ = v159
	var v161 int32
	_ = v161
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v209 int32
	_ = v209
	var v213 int32
	_ = v213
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
	var v227 int32
	_ = v227
	var v229 int32
	_ = v229
	var v231 int64
	_ = v231
	var v233 int64
	_ = v233
	var v241 int32
	_ = v241
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v277 int32
	_ = v277
	var v286 int64
	_ = v286
	var v288 int64
	_ = v288
	var v290 int32
	_ = v290
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v301 int32
	_ = v301
	var v307 int32
	_ = v307
	var v309 int32
	_ = v309
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v315 int64
	_ = v315
	var v318 int32
	_ = v318
	var v321 int64
	_ = v321
	var v323 int32
	_ = v323
	var v327 int64
	_ = v327
	var v328 int64
	_ = v328
	var v330 int32
	_ = v330
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v337 int32
	_ = v337
	var v338 int32
	_ = v338
	var v340 int32
	_ = v340
	var v344 int32
	_ = v344
	var v347 int32
	_ = v347
	var v348 int64
	_ = v348
	var v351, v351__h uint64
	_, _ = v351, v351__h
	var v355, v355__h uint64
	_, _ = v355, v355__h
	var v359, v359__h uint64
	_, _ = v359, v359__h
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v366 int32
	_ = v366
	var v368 int32
	_ = v368
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v374 int32
	_ = v374
	var v379 int32
	_ = v379
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v391 int32
	_ = v391
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v406 int32
	_ = v406
	var v407 int32
	_ = v407
	var v408 int32
	_ = v408
	var v409 int32
	_ = v409
	var v412 int32
	_ = v412
	var v415 int32
	_ = v415
	var v416 int32
	_ = v416
	var v417 int32
	_ = v417
	var v420 int32
	_ = v420
	var v421 int32
	_ = v421
	var v423 int32
	_ = v423
	var v426 int32
	_ = v426
	var v428 int32
	_ = v428
	var v429 int32
	_ = v429
	var v432 int32
	_ = v432
	var v437 int32
	_ = v437
	var v438 int32
	_ = v438
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	var v447 int32
	_ = v447
	var v448 int32
	_ = v448
	var v449 int32
	_ = v449
	var v451 int32
	_ = v451
	var v457 int32
	_ = v457
	var v458 int32
	_ = v458
	var v459 int32
	_ = v459
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v464 int32
	_ = v464
	var v465 int32
	_ = v465
	var v467 int32
	_ = v467
	var v468 int32
	_ = v468
	var v470 int32
	_ = v470
	var v479 int32
	_ = v479
	var v480 int32
	_ = v480
	var v481 int32
	_ = v481
	var v482 int32
	_ = v482
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v489 int32
	_ = v489
	var v493 int32
	_ = v493
	var v494 int32
	_ = v494
	var v497 int32
	_ = v497
	var v499 int32
	_ = v499
	var v500 int32
	_ = v500
	var v503 int32
	_ = v503
	var v506 int32
	_ = v506
	var v507 int32
	_ = v507
	var v508 int32
	_ = v508
	var v512 int32
	_ = v512
	var v513 int32
	_ = v513
	var v516 int32
	_ = v516
	var v519 int32
	_ = v519
	var v523 int32
	_ = v523
	var v524 int32
	_ = v524
	var v527 int32
	_ = v527
	var v530 int32
	_ = v530
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v536 int32
	_ = v536
	var v539 int32
	_ = v539
	var v541 int32
	_ = v541
	var v545 int32
	_ = v545
	var v546 int32
	_ = v546
	var v548 int32
	_ = v548
	var v550 int32
	_ = v550
	var v553 int32
	_ = v553
	var v554 int32
	_ = v554
	var v556 int32
	_ = v556
	var v558 int32
	_ = v558
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v563 int32
	_ = v563
	var v564 int32
	_ = v564
	var v566 int32
	_ = v566
	var v567 int32
	_ = v567
	var v571 int32
	_ = v571
	var v572 int32
	_ = v572
	var v574 int32
	_ = v574
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v580 int32
	_ = v580
	var v582 int32
	_ = v582
	var v583 int32
	_ = v583
	var v585 int32
	_ = v585
	var v586 int32
	_ = v586
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v598 int32
	_ = v598
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v604 int32
	_ = v604
	var v606 int32
	_ = v606
	var v607 int32
	_ = v607
	var v608 int32
	_ = v608
	var v612 int32
	_ = v612
	var v613 int32
	_ = v613
	var v615 int32
	_ = v615
	var v618 int32
	_ = v618
	var v620 int32
	_ = v620
	var v621 int32
	_ = v621
	var v624 int32
	_ = v624
	var v627 int32
	_ = v627
	var v628 int32
	_ = v628
	var v629 int32
	_ = v629
	var v630 int32
	_ = v630
	var v634 int32
	_ = v634
	var v635 int32
	_ = v635
	var v637 int32
	_ = v637
	var v641 int32
	_ = v641
	var v643 int32
	_ = v643
	var v644 int32
	_ = v644
	var v648 int32
	_ = v648
	var v650 int32
	_ = v650
	var v658 int32
	_ = v658
	var v660 int32
	_ = v660
	var v662 int32
	_ = v662
	var v666 int32
	_ = v666
	var v667 int32
	_ = v667
	var v668 int32
	_ = v668
	var v670 int32
	_ = v670
	var v675 int32
	_ = v675
	var v676 int32
	_ = v676
	var v677 int32
	_ = v677
	var v682 int32
	_ = v682
	var v684 int32
	_ = v684
	var v686 int32
	_ = v686
	var v690 int32
	_ = v690
	var v691 int32
	_ = v691
	var v692 int32
	_ = v692
	var v693 int32
	_ = v693
	var v694 int32
	_ = v694
	var v699 int32
	_ = v699
	var v700 int32
	_ = v700
	var v701 int32
	_ = v701
	var v706 int32
	_ = v706
	var v707 int32
	_ = v707
	var v708 int32
	_ = v708
	var v711 int64
	_ = v711
	var v712 int32
	_ = v712
	var v713 int32
	_ = v713
	var v714 int32
	_ = v714
	var v715 int32
	_ = v715
	var v716 int32
	_ = v716
	var v719 int32
	_ = v719
	var v721 int32
	_ = v721
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v732 int32
	_ = v732
	var v733 int32
	_ = v733
	var v735 int32
	_ = v735
	var v748 int32
	_ = v748
	v4 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1480, 4)))
	switch l1 {
	case 0:
		goto L9
	case 1:
		goto L8
	default:
		v748 = v4
		goto L1
	case 3:
		goto L29
	case 4:
		goto L25
	case 5:
		goto L23
	case 6:
		goto L22
	case 7, 18:
		goto L21
	case 8, 19:
		goto L19
	case 9:
		goto L18
	case 12:
		goto L17
	case 13:
		goto L16
	case 14:
		goto L27
	case 15:
		goto L24
	case 16:
		goto L15
	case 17:
		goto L20
	case 20:
		goto L28
	case 21:
		goto L14
	case 22:
		goto L10
	case 23:
		goto L7
	case 24:
		goto L30
	case 27:
		goto L13
	case 28:
		goto L26
	case 29:
		goto L6
	case 30, 31:
		goto L5
	case 33:
		goto L4
	case 36:
		goto L3
	case 42:
		goto L12
	case 48:
		goto L11
	}
L1:
	;
	return v748
L2:
	;
	v748 = int32(0)
	goto L1
L3:
	;
	v731 = v10 + int32(1672)
	v732 = F___pthread_mutex_lock(m, v731)
	mBase = m.M
	v733 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1530, 1))) = uint8(v733)
	v735 = F___pthread_mutex_unlock(m, v731)
	mBase = m.M
	goto L2
L4:
	;
	if v11 == int32(3) {
		v748 = v4
		goto L1
	} else {
		goto L217
	}
L5:
	;
	v650 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 892, 4)))
	if v650 == int32(0) {
		v748 = v4
		goto L1
	} else {
		goto L207
	}
L6:
	;
	v648 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1104, 4))) = v648
	goto L2
L7:
	;
	v643 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
	if v643 != 0 {
		goto L2
	} else {
		goto L206
	}
L8:
	;
	v641 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1114, 1))) = uint8(v641)
	goto L2
L9:
	;
	v637 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1114, 1))) = uint8(v637)
	return v637
L10:
	;
	v554 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1529, 1))))
	if v554 != 0 {
		v604 = v4
		goto L177
	} else {
		goto L178
	}
L11:
	;
	v541 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v541 == int32(0) {
		goto L2
	} else {
		goto L175
	}
L12:
	;
	v409 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v409 == int32(2) {
		v426 = v4
		goto L120
	} else {
		goto L121
	}
L13:
	;
	v400 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1546, 1))) = uint8(v400)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 2))) = uint16(v400)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 4))) = v400
	v406 = F__ma_mark_file_changed_now(m, v10)
	mBase = m.M
	v407 = m.ExcPending
	if v407 != 0 {
		goto L34
	} else {
		goto L118
	}
L14:
	;
	v368 = int32(3)
	v371 = F__ma_flush_table_files(m, l0, v368, v368, v368)
	mBase = m.M
	v372 = m.ExcPending
	if v372 != 0 {
		goto L34
	} else {
		goto L110
	}
L15:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1428, 4)))
	if v307 != 0 {
		v748 = v4
		goto L1
	} else {
		goto L94
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4))) = int32(64)
	goto L2
L17:
	;
	v301 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1076, 4))) = v301
	return v301
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = int32(-1)
	goto L2
L19:
	;
	v245 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v245&int32(64) != 0 {
		goto L82
	} else {
		goto L83
	}
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = int32(1345)
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v241 | int32(8)
	goto L2
L21:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v213 | int32(64)
	v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 364, 4)))
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 4)))
	v219 = v217 + v218
	if v219 != 0 {
		goto L78
	} else {
		goto L79
	}
L22:
	;
	v209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v209 | int32(4)
	goto L2
L23:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v205 & int32(-5)
	goto L2
L24:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v189&int32(16) == int32(0) {
		goto L2
	} else {
		goto L74
	}
L25:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v176&int32(18) == int32(0) {
		v748 = v4
		goto L1
	} else {
		goto L72
	}
L26:
	;
	if v11 != int32(1) {
		goto L2
	} else {
		goto L71
	}
L27:
	;
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	v144 = base.B2i32(v142 == int32(2))
	if v142 == int32(2) {
		v748 = v144
		goto L1
	} else {
		goto L62
	}
L28:
	;
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v115&int32(2) == int32(0) {
		goto L2
	} else {
		goto L59
	}
L29:
	;
	if v11 == int32(3) {
		goto L2
	} else {
		goto L36
	}
L30:
	;
	v12 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v12)
	v14 = int64(-1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 744, 8))) = v14
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4))) = int32(-1)
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v20&int32(2) != 0 {
		goto L31
	} else {
		goto L32
	}
L31:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	v26 = int32(1)
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	v33 = F_reinit_io_cache(m, l0+int32(808), v26, int64(0), int32(base.Ui32(v28)>>(uint(int32(10))%32))&v26)
	mBase = m.M
	v36 = m.ExcPending
	if v36 != 0 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v37&int32(1) | int32(48)
	goto L2
L34:
	;
	return int32(0)
L35:
	;
	goto L33
L36:
	;
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v45 != int32(2) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1188, 4)))
	if v61 != 0 {
		goto L2
	} else {
		goto L41
	}
L38:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1356, 1))))
	if v48&int32(1) == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v53 = m.G1
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+int32(368))), 0, 4)))
	goto L40
L40:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4))) = int32(2)
	return int32(1)
L41:
	;
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v62&int32(16) != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v62 & int32(-17)
	v70 = F_end_io_cache(m, l0+int32(808))
	mBase = m.M
	v71 = m.ExcPending
	if v71 != 0 {
		goto L34
	} else {
		goto L45
	}
L43:
	;
	v74 = v62
	goto L44
L44:
	;
	if v74&int32(50) != 0 {
		goto L2
	} else {
		goto L47
	}
L45:
	;
	if v70 != 0 {
		v748 = v70
		goto L1
	} else {
		goto L46
	}
L46:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	v74 = v72
	goto L44
L47:
	;
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	v80 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8)))
	v82 = v80 + int64(1)
	if l2 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v84 = l2
	goto L50
L49:
	;
	v84 = int32(18126872)
	goto L50
L50:
	;
	v85 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 0, 4))))
	if base.Ui64(v82) < base.Ui64(v85) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v87 = v82
	goto L53
L52:
	;
	v87 = v85
	goto L53
L53:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1476, 4)))
	v97 = F_init_io_cache_ext(m, l0+int32(808), v79, base.I32_wrap_i64(v87), int32(1), int64(0), base.B2i32(v91 != int32(2)), v94&int32(32))
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L34
	} else {
		goto L54
	}
L54:
	;
	if v97 == int32(0) {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v101 | int32(2)
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v105 & int32(-1025)
	goto L57
L56:
	;
	goto L57
L57:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1540, 1))))
	if v109 == int32(0) {
		goto L2
	} else {
		goto L58
	}
L58:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v113 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 8))) = v113
	goto L2
L59:
	;
	v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	v123 = int32(1)
	v124 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 120, 8)))
	v125 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	v130 = F_reinit_io_cache(m, l0+int32(808), v123, v124, int32(base.Ui32(v125)>>(uint(int32(10))%32))&v123)
	mBase = m.M
	v131 = m.ExcPending
	if v131 != 0 {
		goto L34
	} else {
		goto L60
	}
L60:
	;
	v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v132 & int32(-1025)
	v136 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1540, 1))))
	if v136 == int32(0) {
		goto L2
	} else {
		goto L61
	}
L61:
	;
	v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v140 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139)), 40, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 816, 8))) = v140
	goto L2
L62:
	;
	if v11 == int32(3) {
		v748 = v144
		goto L1
	} else {
		goto L63
	}
L63:
	;
	v147 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v147&int32(50) != 0 {
		goto L2
	} else {
		goto L64
	}
L64:
	;
	v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 19, 1))))
	if v150 != 0 {
		goto L2
	} else {
		goto L65
	}
L65:
	;
	v153 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 776, 4)))
	if l2 != 0 {
		goto L66
	} else {
		goto L67
	}
L66:
	;
	v155 = l2
	goto L68
L67:
	;
	v155 = int32(18126872)
	goto L68
L68:
	;
	v156 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v155)), 0, 4)))
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v159 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 40, 8)))
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1476, 4)))
	v164 = F_init_io_cache_ext(m, l0+int32(808), v153, v156, int32(2), v159, int32(1), v161&int32(32))
	mBase = m.M
	v165 = m.ExcPending
	if v165 != 0 {
		goto L34
	} else {
		goto L69
	}
L69:
	;
	if v164 != 0 {
		goto L2
	} else {
		goto L70
	}
L70:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v166 | int32(16)
	v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v170 & int32(-3329)
	goto L2
L71:
	;
	goto L25
L72:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v176 & int32(-19)
	v186 = F_end_io_cache(m, l0+int32(808))
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L34
	} else {
		goto L73
	}
L73:
	;
	return v186
L74:
	;
	v197 = F_my_b_flush_io_cache(m, l0+int32(808), int32(1))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L34
	} else {
		goto L75
	}
L75:
	;
	if v197 == int32(0) {
		v748 = v4
		goto L1
	} else {
		goto L76
	}
L76:
	;
	F__ma_set_fatal_error(m, l0, int32(126))
	mBase = m.M
	v203 = m.ExcPending
	if v203 != 0 {
		goto L34
	} else {
		goto L77
	}
L77:
	;
	return v197
L78:
	;
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v221 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 924, 4)))
	base.MemoryCopy(m, v220+v221<<(uint(int32(1))%32), v220, v219)
	goto L80
L79:
	;
	goto L80
L80:
	;
	v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 4))) = v227
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1100, 4))) = v229
	v231 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8))) = v231
	v233 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8))) = v233
	if l1 == int32(18) {
		goto L2
	} else {
		goto L81
	}
L81:
	;
	goto L20
L82:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1068, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 4)))
	v250 = v248 + v249
	if v250 != 0 {
		goto L85
	} else {
		goto L86
	}
L83:
	;
	v292 = v245
	goto L84
L84:
	;
	v294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1240, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v292 & int32(-73)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 652, 4))) = v294
	goto L2
L85:
	;
	v251 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 352, 4)))
	v252 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 924, 4)))
	base.MemoryCopy(m, v251, v251+v252<<(uint(int32(1))%32), v250)
	goto L87
L86:
	;
	goto L87
L87:
	;
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1096, 4)))
	if l1 == int32(19) {
		goto L88
	} else {
		goto L89
	}
L88:
	;
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	v267 = v261&int32(4096) | v258&int32(-4097)
	goto L90
L89:
	;
	v267 = v258
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v267 | int32(4)
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1100, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4)))
	if v271 != v272 {
		goto L91
	} else {
		goto L92
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1040, 4))) = v271
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 1120, 4)))
	v277 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1116, 1))) = uint8(v277)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 356, 4))) = v276 + v271*int32(116)
	goto L93
L92:
	;
	goto L93
L93:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4))) = int32(0)
	v286 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 704, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v286
	v288 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1064, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 360, 8))) = v288
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	v292 = v290
	goto L84
L94:
	;
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4)))
	if v309 == int32(2) {
		v748 = int32(1)
		goto L1
	} else {
		goto L95
	}
L95:
	;
	v313 = v10 + int32(1672)
	v314 = F___pthread_mutex_lock(m, v313)
	mBase = m.M
	v315 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 288, 8)))
	if v315 == int64(0) {
		goto L96
	} else {
		goto L97
	}
L96:
	;
	v318 = F___pthread_mutex_unlock(m, v313)
	mBase = m.M
	return int32(0)
L97:
	;
	goto L98
L98:
	;
	v321 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	if v321 != v315 {
		goto L99
	} else {
		goto L100
	}
L99:
	;
	v323 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1032, 4))) = v323 | int32(1)
	v327 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v328 = v327
	goto L101
L100:
	;
	v328 = v315
	goto L101
L101:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 288, 8))) = v328
	v330 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))))
	if v330 != 0 {
		goto L102
	} else {
		goto L103
	}
L102:
	;
	v344 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1543, 1))))
	if v344 == int32(0) {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	v331 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))) = uint8(v331)
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 336, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 336, 4))) = v333 | int32(9)
	v337 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1535, 1))))
	if v337 != 0 {
		goto L102
	} else {
		goto L104
	}
L104:
	;
	v338 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1535, 1))) = uint8(v338)
	v340 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 4))) = v340 + v338
	goto L102
L105:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v348 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v347)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 72, 8))) = v348
	base.Simd_p_fx92(m, v347, v10)
	goto L107
L106:
	;
	goto L107
L107:
	;
	v364 = F__ma_state_info_write(m, v10, int32(3))
	mBase = m.M
	v365 = m.ExcPending
	if v365 != 0 {
		goto L34
	} else {
		goto L108
	}
L108:
	;
	v366 = F___pthread_mutex_unlock(m, v313)
	mBase = m.M
	return v364
L109:
	;
	v387 = int32(27393888)
	v388 = F___pthread_mutex_lock(m, v387)
	mBase = m.M
	v390 = v10 + int32(1672)
	v391 = F___pthread_mutex_lock(m, v390)
	mBase = m.M
	v392 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1352, 4))) = v392
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1849, 1))) = uint8(v392)
	v396 = F___pthread_mutex_unlock(m, v390)
	mBase = m.M
	v398 = F___pthread_mutex_unlock(m, v387)
	mBase = m.M
	return v385
L110:
	;
	if v371 != 0 {
		goto L111
	} else {
		goto L112
	}
L111:
	;
	v385 = int32(1)
	goto L109
L112:
	;
	goto L113
L113:
	;
	v374 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))))
	if v374 == int32(0) {
		goto L114
	} else {
		goto L115
	}
L114:
	;
	v385 = int32(0)
	goto L109
L115:
	;
	goto L116
L116:
	;
	v379 = v10 + int32(1672)
	v380 = F___pthread_mutex_lock(m, v379)
	mBase = m.M
	v382 = F__ma_state_info_write(m, v10, int32(3))
	mBase = m.M
	v383 = m.ExcPending
	if v383 != 0 {
		goto L34
	} else {
		goto L117
	}
L117:
	;
	v384 = F___pthread_mutex_unlock(m, v379)
	mBase = m.M
	v385 = v382
	goto L109
L118:
	;
	v408 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1529, 1))))
	if v408 != 0 {
		v748 = v4
		goto L1
	} else {
		goto L119
	}
L119:
	;
	goto L12
L120:
	;
	v428 = v10 + int32(1672)
	v429 = F___pthread_mutex_lock(m, v428)
	mBase = m.M
	if l1 == int32(27) {
		goto L128
	} else {
		goto L129
	}
L121:
	;
	v412 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1111, 1))))
	if v412 != 0 {
		v426 = v4
		goto L120
	} else {
		goto L122
	}
L122:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1111, 1))) = uint8(v409)
	v415 = F_maria_lock_database(m, l0, int32(2))
	mBase = m.M
	v416 = m.ExcPending
	if v416 != 0 {
		goto L34
	} else {
		goto L123
	}
L123:
	;
	if v415 != 0 {
		goto L124
	} else {
		goto L125
	}
L124:
	;
	v417 = m.G1
	v420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v417+int32(368))), 0, 4)))
	goto L127
L125:
	;
	v423 = int32(0)
	goto L126
L126:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1084, 4))) = int32(2)
	v426 = v423
	goto L120
L127:
	;
	v421 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v420)), 0, 4)))
	v423 = v421
	goto L126
L128:
	;
	v438 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v438 != 0 {
		goto L132
	} else {
		goto L133
	}
L129:
	;
	v432 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1396, 4)))
	if v432 < int32(0) {
		goto L128
	} else {
		goto L130
	}
L130:
	;
	F__ma_decrement_open_count(m, l0, int32(0))
	mBase = m.M
	v437 = m.ExcPending
	if v437 != 0 {
		goto L34
	} else {
		goto L131
	}
L131:
	;
	goto L128
L132:
	;
	F__ma_remove_table_from_trnman(m, l0)
	mBase = m.M
	v440 = m.ExcPending
	if v440 != 0 {
		goto L34
	} else {
		goto L135
	}
L133:
	;
	goto L134
L134:
	;
	F__ma_reset_state(m, l0)
	mBase = m.M
	v447 = m.ExcPending
	if v447 != 0 {
		goto L34
	} else {
		goto L136
	}
L135:
	;
	v442 = v10 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v442
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v442
	goto L134
L136:
	;
	v448 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1535, 1))))
	v449 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1535, 1))) = uint8(v449)
	v451 = F___pthread_mutex_unlock(m, v428)
	mBase = m.M
	if l1 != int32(27) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v457 = v449
	goto L139
L138:
	;
	v457 = int32(2)
	goto L139
L139:
	;
	v458 = F__ma_flush_table_files(m, l0, int32(3), v457, v457)
	mBase = m.M
	v459 = m.ExcPending
	if v459 != 0 {
		goto L34
	} else {
		goto L140
	}
L140:
	;
	if v458 != 0 {
		goto L141
	} else {
		goto L142
	}
L141:
	;
	v460 = m.G1
	v463 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v460+int32(368))), 0, 4)))
	goto L144
L142:
	;
	v467 = v426
	goto L143
L143:
	;
	v468 = F___pthread_mutex_lock(m, v428)
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1535, 1))) = uint8(v448)
	v470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	if v470&int32(18) != 0 {
		goto L145
	} else {
		goto L146
	}
L144:
	;
	v464 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v463)), 0, 4)))
	v465 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))) = uint8(v465)
	v467 = v464
	goto L143
L145:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v470 & int32(-19)
	v479 = F_end_io_cache(m, l0+int32(808))
	mBase = m.M
	v480 = m.ExcPending
	if v480 != 0 {
		goto L34
	} else {
		goto L148
	}
L146:
	;
	v482 = v467
	goto L147
L147:
	;
	v483 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1396, 4)))
	if v483 < int32(0) {
		v512 = v482
		goto L152
	} else {
		goto L153
	}
L148:
	;
	if v479 != 0 {
		goto L149
	} else {
		goto L150
	}
L149:
	;
	v481 = int32(1)
	goto L151
L150:
	;
	v481 = v467
	goto L151
L151:
	;
	v482 = v481
	goto L147
L152:
	;
	v513 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1480, 4)))
	if v513 != int32(3) {
		v536 = v512
		goto L166
	} else {
		goto L167
	}
L153:
	;
	v486 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1428, 4)))
	if v486 != 0 {
		v512 = v482
		goto L152
	} else {
		goto L154
	}
L154:
	;
	if l1 != int32(27) {
		goto L155
	} else {
		goto L156
	}
L155:
	;
	v489 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))))
	if v489 == int32(0) {
		v512 = v482
		goto L152
	} else {
		goto L158
	}
L156:
	;
	goto L157
L157:
	;
	v508 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 332, 4))) = v508
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 2))) = uint16(v508)
	v512 = v482
	goto L152
L158:
	;
	v493 = F__ma_state_info_write(m, v10, int32(3))
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L34
	} else {
		goto L159
	}
L159:
	;
	if v493 == int32(0) {
		goto L160
	} else {
		goto L161
	}
L160:
	;
	v497 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1396, 4)))
	v499 = F_my_sync(m, v497, int32(0))
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L34
	} else {
		goto L163
	}
L161:
	;
	goto L162
L162:
	;
	v503 = m.G1
	v506 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v503+int32(368))), 0, 4)))
	goto L165
L163:
	;
	if v499 == int32(0) {
		v512 = v482
		goto L152
	} else {
		goto L164
	}
L164:
	;
	goto L162
L165:
	;
	v507 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v506)), 0, 4)))
	v512 = v507
	goto L152
L166:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1352, 4))) = int32(0)
	v539 = F___pthread_mutex_unlock(m, v428)
	mBase = m.M
	return v536
L167:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1888, 4)))
	if v516 < int32(0) {
		v536 = v512
		goto L166
	} else {
		goto L168
	}
L168:
	;
	v519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1428, 4)))
	if v519 != 0 {
		v536 = v512
		goto L166
	} else {
		goto L169
	}
L169:
	;
	if l1 == int32(27) {
		v532 = v512
		goto L170
	} else {
		goto L171
	}
L170:
	;
	v533 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1849, 1))) = uint8(v533)
	v536 = v532
	goto L166
L171:
	;
	v523 = F_my_sync(m, v516, int32(0))
	mBase = m.M
	v524 = m.ExcPending
	if v524 != 0 {
		goto L34
	} else {
		goto L172
	}
L172:
	;
	if v523 == int32(0) {
		v532 = v512
		goto L170
	} else {
		goto L173
	}
L173:
	;
	v527 = m.G1
	v530 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v527+int32(368))), 0, 4)))
	goto L174
L174:
	;
	v531 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v530)), 0, 4)))
	v532 = v531
	goto L170
L175:
	;
	v545 = v10 + int32(1672)
	v546 = F___pthread_mutex_lock(m, v545)
	mBase = m.M
	F__ma_remove_table_from_trnman(m, l0)
	mBase = m.M
	v548 = m.ExcPending
	if v548 != 0 {
		goto L34
	} else {
		goto L176
	}
L176:
	;
	v550 = v10 + int32(24)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v550
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 80, 4))) = v550
	v553 = F___pthread_mutex_unlock(m, v545)
	mBase = m.M
	goto L2
L177:
	;
	v606 = v10 + int32(1672)
	v607 = F___pthread_mutex_lock(m, v606)
	mBase = m.M
	v608 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))) = uint8(v608)
	F__ma_decrement_open_count(m, l0, v608)
	mBase = m.M
	v612 = m.ExcPending
	if v612 != 0 {
		goto L34
	} else {
		goto L196
	}
L178:
	;
	v556 = int32(0)
	v558 = F__ma_flush_table_files(m, l0, int32(3), v556, v556)
	mBase = m.M
	v559 = m.ExcPending
	if v559 != 0 {
		goto L34
	} else {
		goto L180
	}
L179:
	;
	v586 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 1))))
	if v586&int32(16) == int32(0) {
		v604 = v585
		goto L177
	} else {
		goto L192
	}
L180:
	;
	if v558 != 0 {
		goto L181
	} else {
		goto L182
	}
L181:
	;
	v560 = m.G1
	v563 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v560+int32(368))), 0, 4)))
	goto L184
L182:
	;
	goto L183
L183:
	;
	v566 = int32(0)
	v567 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))))
	if v567 == v566 {
		v585 = v566
		goto L179
	} else {
		goto L186
	}
L184:
	;
	v564 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v563)), 0, 4)))
	if v564 != 0 {
		v585 = v564
		goto L179
	} else {
		goto L185
	}
L185:
	;
	goto L183
L186:
	;
	v571 = v10 + int32(1672)
	v572 = F___pthread_mutex_lock(m, v571)
	mBase = m.M
	v574 = F__ma_state_info_write(m, v10, int32(3))
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L34
	} else {
		goto L187
	}
L187:
	;
	if v574 != 0 {
		goto L188
	} else {
		goto L189
	}
L188:
	;
	v576 = m.G1
	v579 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v576+int32(368))), 0, 4)))
	goto L191
L189:
	;
	v582 = int32(0)
	goto L190
L190:
	;
	v583 = F___pthread_mutex_unlock(m, v571)
	mBase = m.M
	v585 = v582
	goto L179
L191:
	;
	v580 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v579)), 0, 4)))
	v582 = v580
	goto L190
L192:
	;
	v594 = F_my_b_flush_io_cache(m, l0+int32(808), int32(0))
	mBase = m.M
	v595 = m.ExcPending
	if v595 != 0 {
		goto L34
	} else {
		goto L193
	}
L193:
	;
	if v594 == int32(0) {
		v604 = v585
		goto L177
	} else {
		goto L194
	}
L194:
	;
	v598 = m.G1
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v598+int32(368))), 0, 4)))
	goto L195
L195:
	;
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v601)), 0, 4)))
	v604 = v602
	goto L177
L196:
	;
	v613 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1112, 1))) = uint8(v613)
	v615 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1536, 1))))
	if v615 == v613 {
		v629 = v604
		goto L197
	} else {
		goto L198
	}
L197:
	;
	if v629 != 0 {
		goto L202
	} else {
		goto L203
	}
L198:
	;
	v618 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1536, 1))) = uint8(v618)
	v620 = F__ma_sync_table_files(m, l0)
	mBase = m.M
	v621 = m.ExcPending
	if v621 != 0 {
		goto L34
	} else {
		goto L199
	}
L199:
	;
	if v620 == int32(0) {
		v629 = v604
		goto L197
	} else {
		goto L200
	}
L200:
	;
	v624 = m.G1
	v627 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v624+int32(368))), 0, 4)))
	goto L201
L201:
	;
	v628 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v627)), 0, 4)))
	v629 = v628
	goto L197
L202:
	;
	v630 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1534, 1))) = uint8(v630)
	F__ma_set_fatal_error(m, l0, int32(126))
	mBase = m.M
	v634 = m.ExcPending
	if v634 != 0 {
		goto L34
	} else {
		goto L205
	}
L203:
	;
	goto L204
L204:
	;
	v635 = F___pthread_mutex_unlock(m, v606)
	mBase = m.M
	return v629
L205:
	;
	goto L204
L206:
	;
	v644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1024, 4))) = v644 | int32(32)
	goto L2
L207:
	;
	if l1 != int32(30) {
		goto L208
	} else {
		goto L209
	}
L208:
	;
	v658 = int32(42)
	v660 = v10
	v662 = int32(0)
	goto L211
L209:
	;
	goto L210
L210:
	;
	v682 = int32(42)
	v684 = v10
	v686 = int32(0)
	goto L214
L211:
	;
	v666 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v660)), 1120, 4)))
	v667 = v666 + v658
	v668 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 2))))
	v670 = v668 & int32(65534)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v667)), 0, 2))) = uint16(v670)
	v675 = v662 + int32(1)
	v676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v676)), 892, 4)))
	if base.Ui32(v675) < base.Ui32(v677) {
		v658 = v658 + int32(116)
		v660 = v676
		v662 = v675
		goto L211
	} else {
		goto L213
	}
L212:
	;
	v748 = v4
	goto L1
L213:
	;
	goto L212
L214:
	;
	v690 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v684)), 1120, 4)))
	v691 = v690 + v682
	v692 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 2))))
	v693 = int32(1)
	v694 = v692 | v693
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v691)), 0, 2))) = uint16(v694)
	v699 = v686 + v693
	v700 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v701 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v700)), 892, 4)))
	if base.Ui32(v699) < base.Ui32(v701) {
		v682 = v682 + int32(116)
		v684 = v700
		v686 = v699
		goto L214
	} else {
		goto L216
	}
L215:
	;
	v748 = v4
	goto L1
L216:
	;
	goto L215
L217:
	;
	v706 = v10 + int32(1672)
	v707 = F___pthread_mutex_lock(m, v706)
	mBase = m.M
	v708 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1188, 4)))
	if v708 == int32(0) {
		goto L218
	} else {
		goto L219
	}
L218:
	;
	v711 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 64, 8)))
	v712 = F__ma_dynmap_file(m, l0, v711)
	mBase = m.M
	v713 = m.ExcPending
	if v713 != 0 {
		goto L34
	} else {
		goto L221
	}
L219:
	;
	goto L220
L220:
	;
	v727 = F___pthread_mutex_unlock(m, v706)
	mBase = m.M
	return int32(0)
L221:
	;
	if v712 != 0 {
		goto L222
	} else {
		goto L223
	}
L222:
	;
	v714 = m.G1
	v715 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v714)), 0, 4)))
	v716 = m.G1
	v719 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v716+int32(368))), 0, 4)))
	goto L225
L223:
	;
	goto L224
L224:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1320, 4))) = int32(1346)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 1316, 4))) = int32(1347)
	goto L220
L225:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v719)), 0, 4))) = v715
	v721 = F___pthread_mutex_unlock(m, v706)
	mBase = m.M
	return v715
}
func F_maria_ft_parse(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v20 int32
	_ = v20
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(1183)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1184)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 12, 4))) = v10 + int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4))) = l0
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 16, 4))) = v20
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 20, 4))) = l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 24, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 32, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = l5
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 4)))
	v28 = m.T0[v27].(func(*base.Module, int32) int32)(m, l4)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		return int32(0)
	} else {
		m.G0 = v10 + int32(16)
		return v28
	}
}
func F_maria_rtree_insert_level(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int64
	_ = v25
	var v34 int64
	_ = v34
	var v37 int32
	_ = v37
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
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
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
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v91 int32
	_ = v91
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v155 int32
	_ = v155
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
	var v170 int32
	_ = v170
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v192 int32
	_ = v192
	var v197 int64
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v206 int32
	_ = v206
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v221 int32
	_ = v221
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v236 int32
	_ = v236
	var v240 int32
	_ = v240
	var v241 int32
	_ = v241
	var v244 int64
	_ = v244
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v252 int32
	_ = v252
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int64
	_ = v266
	var v268 int32
	_ = v268
	var v271 int64
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v292 int32
	_ = v292
	var v297 int32
	_ = v297
	var v298 int32
	_ = v298
	var v301 int32
	_ = v301
	var v313 int32
	_ = v313
	v14 = m.G0
	v16 = v14 - int32(112)
	m.G0 = v16
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 260, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
	v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19+v21<<(uint(int32(3))%32))), 0, 8)))
	if v25 == int64(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4))) = v16 + int32(8)
		v34 = F__ma_new(m, l0, int32(3), v16+int32(32))
		mBase = m.M
		v37 = m.ExcPending
		if v37 != 0 {
			return int32(0)
		} else {
			if v34 == int64(-1) {
				v313 = int32(-1)
				m.G0 = v16 + int32(112)
				return v313
			} else {
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 32, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 8, 4)))
				v42 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1117, 1))) = uint8(v42)
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1464, 4)))
				if v44 != 0 {
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
					base.MemoryFill(m, v45, int32(0), v44)
				} else {
				}
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
				v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v48+v49-int32(4))), 0, 1))) = uint8(v53)
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
				v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
				v58 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+v56-v58)), 0, 1))) = uint8(v55)
				v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
				v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
				v64 = int32(2)
				v66 = int32(8)
				v67 = int32(base.Ui32(v55) >> (uint(v66) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61+v62-v64)), 0, 1))) = uint8(v67)
				v70 = v16 + int32(48)
				v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 596, 4)))
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 16, 8))) = v34
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 8, 4))) = v71
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 4, 4))) = v20
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 0, 4))) = l0
				v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1380, 4)))
				v79 = v71 + v78
				v82 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79-v64)), 0, 1))))
				v87 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79-v58)), 0, 1))))
				v88 = v82<<(uint(v66)%32) | v87
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 28, 4))) = v88
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 24, 4))) = v88
				v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 1380, 4)))
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+v91-int32(3))), 0, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 36, 4))) = v95
				if v95&v58 != 0 {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v73)), 888, 4)))
					v101 = v100
				} else {
					v101 = int32(0)
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70)), 32, 4))) = v101
				v103 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1543, 1))))
				if v103 != 0 {
					v104 = int32(1)
					v108 = F__ma_log_new(m, v16+int32(48), v104)
					mBase = m.M
					v109 = m.ExcPending
					if v109 != 0 {
						return int32(0)
					} else {
						if v108 != 0 {
							v313 = v104
							m.G0 = v16 + int32(112)
							return v313
						} else {
							v114 = F_maria_rtree_add_key(m, l1, v16+int32(48), int32(0))
							mBase = m.M
							v115 = m.ExcPending
							if v115 != 0 {
								return int32(0)
							} else {
								v119 = F__ma_write_keypage(m, v16+int32(48), v41, int32(3))
								mBase = m.M
								v120 = m.ExcPending
								if v120 != 0 {
									return int32(0)
								} else {
									if v119 != 0 {
										v313 = int32(1)
									} else {
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v34
										v313 = v114
									}
									m.G0 = v16 + int32(112)
									return v313
								}
							}
						}
					}
				} else {
					v114 = F_maria_rtree_add_key(m, l1, v16+int32(48), int32(0))
					mBase = m.M
					v115 = m.ExcPending
					if v115 != 0 {
						return int32(0)
					} else {
						v119 = F__ma_write_keypage(m, v16+int32(48), v41, int32(3))
						mBase = m.M
						v120 = m.ExcPending
						if v120 != 0 {
							return int32(0)
						} else {
							if v119 != 0 {
								v313 = int32(1)
							} else {
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v34
								v313 = v114
							}
							m.G0 = v16 + int32(112)
							return v313
						}
					}
				}
			}
		}
	} else {
		v126 = F_maria_rtree_insert_req(m, l0, l1, v25, v16+int32(96), l2, int32(0))
		mBase = m.M
		v127 = m.ExcPending
		if v127 != 0 {
			return int32(0)
		} else {
			if v126 != int32(1) {
				v313 = v126
				m.G0 = v16 + int32(112)
				return v313
			} else {
				v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 888, 4)))
				v131 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
				v132 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 56, 2))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4))) = v16 + int32(32)
				v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
				v139 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v138)), 0, 4)))
				v140 = v16 + int32(108) - v139
				v141 = v132 + v131
				if base.Ui32(v140) <= base.Ui32(v141+int32(32768)) {
					v160 = F_my_malloc(m, v141, int32(65552))
					mBase = m.M
					v161 = m.ExcPending
					if v161 != 0 {
						return int32(0)
					} else {
						if v160 == int32(0) {
							v298 = m.G1
							v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(368))), 0, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4))) = int32(128)
							v313 = int32(-1)
							m.G0 = v16 + int32(112)
							return v313
						} else {
							v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
							v165 = v160
							v166 = int32(0)
							v167 = v164
							if v167 != 0 {
								base.MemoryFill(m, v165, int32(0), v167)
							} else {
							}
							v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
							v172 = int32(3)
							v174 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v170-v172)), 0, 1))) = uint8(v174)
							v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
							v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v176-int32(4))), 0, 1))) = uint8(v180)
							v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v182-v174)), 0, 1))) = uint8(v182)
							v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
							v192 = int32(base.Ui32(v182) >> (uint(int32(8)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v187-int32(2))), 0, 1))) = uint8(v192)
							v197 = F__ma_new(m, l0, v172, v16+int32(28))
							mBase = m.M
							v198 = m.ExcPending
							if v198 != 0 {
								return int32(0)
							} else {
								if v197 == int64(-1) {
									if v166 != 0 {
										v313 = int32(-1)
										m.G0 = v16 + int32(112)
										return v313
									} else {
										F_my_free(m, v165)
										mBase = m.M
										v297 = m.ExcPending
										if v297 != 0 {
											return int32(0)
										} else {
											v313 = int32(-1)
											m.G0 = v16 + int32(112)
											return v313
										}
									}
								} else {
									v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
									v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
									v204 = v16 + int32(48)
									v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 8))) = v197
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v165
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = v20
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = l0
									v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1380, 4)))
									v212 = v165 + v211
									v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-int32(2))), 0, 1))))
									v218 = int32(1)
									v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-v218)), 0, 1))))
									v221 = v215<<(uint(int32(8))%32) | v220
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 28, 4))) = v221
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 24, 4))) = v221
									v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1380, 4)))
									v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v224-int32(3))), 0, 1))))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 36, 4))) = v228
									if v228&v218 != 0 {
										v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 888, 4)))
										v234 = v233
									} else {
										v234 = int32(0)
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 32, 4))) = v234
									v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1543, 1))))
									if v236 != 0 {
										v240 = F__ma_log_new(m, v16+int32(48), int32(1))
										mBase = m.M
										v241 = m.ExcPending
										if v241 != 0 {
											return int32(0)
										} else {
											if v240 != 0 {
												if v166 != 0 {
													v313 = int32(-1)
													m.G0 = v16 + int32(112)
													return v313
												} else {
													F_my_free(m, v165)
													mBase = m.M
													v297 = m.ExcPending
													if v297 != 0 {
														return int32(0)
													} else {
														v313 = int32(-1)
														m.G0 = v16 + int32(112)
														return v313
													}
												}
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
												v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
												*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v244
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
												v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
												v248 = v165 + v247
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v248 + v130
												F__ma_kpointer(m, l0, v248, v25)
												mBase = m.M
												v252 = m.ExcPending
												if v252 != 0 {
													return int32(0)
												} else {
													v255 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v25)
													mBase = m.M
													v256 = m.ExcPending
													if v256 != 0 {
														return int32(0)
													} else {
														if v255 != 0 {
															if v166 != 0 {
																v313 = int32(-1)
																m.G0 = v16 + int32(112)
																return v313
															} else {
																F_my_free(m, v165)
																mBase = m.M
																v297 = m.ExcPending
																if v297 != 0 {
																	return int32(0)
																} else {
																	v313 = int32(-1)
																	m.G0 = v16 + int32(112)
																	return v313
																}
															}
														} else {
															v262 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
															mBase = m.M
															v263 = m.ExcPending
															if v263 != 0 {
																return int32(0)
															} else {
																if v262 == int32(-1) {
																	if v166 != 0 {
																		v313 = int32(-1)
																		m.G0 = v16 + int32(112)
																		return v313
																	} else {
																		F_my_free(m, v165)
																		mBase = m.M
																		v297 = m.ExcPending
																		if v297 != 0 {
																			return int32(0)
																		} else {
																			v313 = int32(-1)
																			m.G0 = v16 + int32(112)
																			return v313
																		}
																	}
																} else {
																	v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																	F__ma_kpointer(m, l0, v248, v266)
																	mBase = m.M
																	v268 = m.ExcPending
																	if v268 != 0 {
																		return int32(0)
																	} else {
																		v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																		v272 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v271)
																		mBase = m.M
																		v273 = m.ExcPending
																		if v273 != 0 {
																			return int32(0)
																		} else {
																			if v272 != 0 {
																				if v166 != 0 {
																					v313 = int32(-1)
																					m.G0 = v16 + int32(112)
																					return v313
																				} else {
																					F_my_free(m, v165)
																					mBase = m.M
																					v297 = m.ExcPending
																					if v297 != 0 {
																						return int32(0)
																					} else {
																						v313 = int32(-1)
																						m.G0 = v16 + int32(112)
																						return v313
																					}
																				}
																			} else {
																				v279 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																				mBase = m.M
																				v280 = m.ExcPending
																				if v280 != 0 {
																					return int32(0)
																				} else {
																					if v279 == int32(-1) {
																						if v166 != 0 {
																							v313 = int32(-1)
																							m.G0 = v16 + int32(112)
																							return v313
																						} else {
																							F_my_free(m, v165)
																							mBase = m.M
																							v297 = m.ExcPending
																							if v297 != 0 {
																								return int32(0)
																							} else {
																								v313 = int32(-1)
																								m.G0 = v16 + int32(112)
																								return v313
																							}
																						}
																					} else {
																						v286 = F__ma_write_keypage(m, v16+int32(48), v202, int32(3))
																						mBase = m.M
																						v287 = m.ExcPending
																						if v287 != 0 {
																							return int32(0)
																						} else {
																							if v286 != 0 {
																								if v166 != 0 {
																									v313 = int32(-1)
																									m.G0 = v16 + int32(112)
																									return v313
																								} else {
																									F_my_free(m, v165)
																									mBase = m.M
																									v297 = m.ExcPending
																									if v297 != 0 {
																										return int32(0)
																									} else {
																										v313 = int32(-1)
																										m.G0 = v16 + int32(112)
																										return v313
																									}
																								}
																							} else {
																								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v197
																								if v166 == int32(0) {
																									F_my_free(m, v165)
																									mBase = m.M
																									v292 = m.ExcPending
																									if v292 != 0 {
																										return int32(0)
																									} else {
																										v313 = int32(1)
																										m.G0 = v16 + int32(112)
																										return v313
																									}
																								} else {
																									v313 = int32(1)
																									m.G0 = v16 + int32(112)
																									return v313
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
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
										v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v244
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
										v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
										v248 = v165 + v247
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v248 + v130
										F__ma_kpointer(m, l0, v248, v25)
										mBase = m.M
										v252 = m.ExcPending
										if v252 != 0 {
											return int32(0)
										} else {
											v255 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v25)
											mBase = m.M
											v256 = m.ExcPending
											if v256 != 0 {
												return int32(0)
											} else {
												if v255 != 0 {
													if v166 != 0 {
														v313 = int32(-1)
														m.G0 = v16 + int32(112)
														return v313
													} else {
														F_my_free(m, v165)
														mBase = m.M
														v297 = m.ExcPending
														if v297 != 0 {
															return int32(0)
														} else {
															v313 = int32(-1)
															m.G0 = v16 + int32(112)
															return v313
														}
													}
												} else {
													v262 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
													mBase = m.M
													v263 = m.ExcPending
													if v263 != 0 {
														return int32(0)
													} else {
														if v262 == int32(-1) {
															if v166 != 0 {
																v313 = int32(-1)
																m.G0 = v16 + int32(112)
																return v313
															} else {
																F_my_free(m, v165)
																mBase = m.M
																v297 = m.ExcPending
																if v297 != 0 {
																	return int32(0)
																} else {
																	v313 = int32(-1)
																	m.G0 = v16 + int32(112)
																	return v313
																}
															}
														} else {
															v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
															F__ma_kpointer(m, l0, v248, v266)
															mBase = m.M
															v268 = m.ExcPending
															if v268 != 0 {
																return int32(0)
															} else {
																v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																v272 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v271)
																mBase = m.M
																v273 = m.ExcPending
																if v273 != 0 {
																	return int32(0)
																} else {
																	if v272 != 0 {
																		if v166 != 0 {
																			v313 = int32(-1)
																			m.G0 = v16 + int32(112)
																			return v313
																		} else {
																			F_my_free(m, v165)
																			mBase = m.M
																			v297 = m.ExcPending
																			if v297 != 0 {
																				return int32(0)
																			} else {
																				v313 = int32(-1)
																				m.G0 = v16 + int32(112)
																				return v313
																			}
																		}
																	} else {
																		v279 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																		mBase = m.M
																		v280 = m.ExcPending
																		if v280 != 0 {
																			return int32(0)
																		} else {
																			if v279 == int32(-1) {
																				if v166 != 0 {
																					v313 = int32(-1)
																					m.G0 = v16 + int32(112)
																					return v313
																				} else {
																					F_my_free(m, v165)
																					mBase = m.M
																					v297 = m.ExcPending
																					if v297 != 0 {
																						return int32(0)
																					} else {
																						v313 = int32(-1)
																						m.G0 = v16 + int32(112)
																						return v313
																					}
																				}
																			} else {
																				v286 = F__ma_write_keypage(m, v16+int32(48), v202, int32(3))
																				mBase = m.M
																				v287 = m.ExcPending
																				if v287 != 0 {
																					return int32(0)
																				} else {
																					if v286 != 0 {
																						if v166 != 0 {
																							v313 = int32(-1)
																							m.G0 = v16 + int32(112)
																							return v313
																						} else {
																							F_my_free(m, v165)
																							mBase = m.M
																							v297 = m.ExcPending
																							if v297 != 0 {
																								return int32(0)
																							} else {
																								v313 = int32(-1)
																								m.G0 = v16 + int32(112)
																								return v313
																							}
																						}
																					} else {
																						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v197
																						if v166 == int32(0) {
																							F_my_free(m, v165)
																							mBase = m.M
																							v292 = m.ExcPending
																							if v292 != 0 {
																								return int32(0)
																							} else {
																								v313 = int32(1)
																								m.G0 = v16 + int32(112)
																								return v313
																							}
																						} else {
																							v313 = int32(1)
																							m.G0 = v16 + int32(112)
																							return v313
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
					if base.B2i32(base.Ui32(int32(4096)) < base.Ui32(v141))&base.B2i32(base.Ui32(v140) <= base.Ui32(v141+int32(65536))) != 0 {
						v160 = F_my_malloc(m, v141, int32(65552))
						mBase = m.M
						v161 = m.ExcPending
						if v161 != 0 {
							return int32(0)
						} else {
							if v160 == int32(0) {
								v298 = m.G1
								v301 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v298+int32(368))), 0, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v301)), 0, 4))) = int32(128)
								v313 = int32(-1)
								m.G0 = v16 + int32(112)
								return v313
							} else {
								v164 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
								v165 = v160
								v166 = int32(0)
								v167 = v164
								if v167 != 0 {
									base.MemoryFill(m, v165, int32(0), v167)
								} else {
								}
								v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
								v172 = int32(3)
								v174 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v170-v172)), 0, 1))) = uint8(v174)
								v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
								v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v176-int32(4))), 0, 1))) = uint8(v180)
								v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v182-v174)), 0, 1))) = uint8(v182)
								v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
								v192 = int32(base.Ui32(v182) >> (uint(int32(8)) % 32))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v187-int32(2))), 0, 1))) = uint8(v192)
								v197 = F__ma_new(m, l0, v172, v16+int32(28))
								mBase = m.M
								v198 = m.ExcPending
								if v198 != 0 {
									return int32(0)
								} else {
									if v197 == int64(-1) {
										if v166 != 0 {
											v313 = int32(-1)
											m.G0 = v16 + int32(112)
											return v313
										} else {
											F_my_free(m, v165)
											mBase = m.M
											v297 = m.ExcPending
											if v297 != 0 {
												return int32(0)
											} else {
												v313 = int32(-1)
												m.G0 = v16 + int32(112)
												return v313
											}
										}
									} else {
										v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
										v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
										v204 = v16 + int32(48)
										v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 8))) = v197
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v165
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = v20
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = l0
										v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1380, 4)))
										v212 = v165 + v211
										v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-int32(2))), 0, 1))))
										v218 = int32(1)
										v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-v218)), 0, 1))))
										v221 = v215<<(uint(int32(8))%32) | v220
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 28, 4))) = v221
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 24, 4))) = v221
										v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1380, 4)))
										v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v224-int32(3))), 0, 1))))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 36, 4))) = v228
										if v228&v218 != 0 {
											v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 888, 4)))
											v234 = v233
										} else {
											v234 = int32(0)
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 32, 4))) = v234
										v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1543, 1))))
										if v236 != 0 {
											v240 = F__ma_log_new(m, v16+int32(48), int32(1))
											mBase = m.M
											v241 = m.ExcPending
											if v241 != 0 {
												return int32(0)
											} else {
												if v240 != 0 {
													if v166 != 0 {
														v313 = int32(-1)
														m.G0 = v16 + int32(112)
														return v313
													} else {
														F_my_free(m, v165)
														mBase = m.M
														v297 = m.ExcPending
														if v297 != 0 {
															return int32(0)
														} else {
															v313 = int32(-1)
															m.G0 = v16 + int32(112)
															return v313
														}
													}
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
													v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
													*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v244
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
													v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
													v248 = v165 + v247
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v248 + v130
													F__ma_kpointer(m, l0, v248, v25)
													mBase = m.M
													v252 = m.ExcPending
													if v252 != 0 {
														return int32(0)
													} else {
														v255 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v25)
														mBase = m.M
														v256 = m.ExcPending
														if v256 != 0 {
															return int32(0)
														} else {
															if v255 != 0 {
																if v166 != 0 {
																	v313 = int32(-1)
																	m.G0 = v16 + int32(112)
																	return v313
																} else {
																	F_my_free(m, v165)
																	mBase = m.M
																	v297 = m.ExcPending
																	if v297 != 0 {
																		return int32(0)
																	} else {
																		v313 = int32(-1)
																		m.G0 = v16 + int32(112)
																		return v313
																	}
																}
															} else {
																v262 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																mBase = m.M
																v263 = m.ExcPending
																if v263 != 0 {
																	return int32(0)
																} else {
																	if v262 == int32(-1) {
																		if v166 != 0 {
																			v313 = int32(-1)
																			m.G0 = v16 + int32(112)
																			return v313
																		} else {
																			F_my_free(m, v165)
																			mBase = m.M
																			v297 = m.ExcPending
																			if v297 != 0 {
																				return int32(0)
																			} else {
																				v313 = int32(-1)
																				m.G0 = v16 + int32(112)
																				return v313
																			}
																		}
																	} else {
																		v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																		F__ma_kpointer(m, l0, v248, v266)
																		mBase = m.M
																		v268 = m.ExcPending
																		if v268 != 0 {
																			return int32(0)
																		} else {
																			v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																			v272 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v271)
																			mBase = m.M
																			v273 = m.ExcPending
																			if v273 != 0 {
																				return int32(0)
																			} else {
																				if v272 != 0 {
																					if v166 != 0 {
																						v313 = int32(-1)
																						m.G0 = v16 + int32(112)
																						return v313
																					} else {
																						F_my_free(m, v165)
																						mBase = m.M
																						v297 = m.ExcPending
																						if v297 != 0 {
																							return int32(0)
																						} else {
																							v313 = int32(-1)
																							m.G0 = v16 + int32(112)
																							return v313
																						}
																					}
																				} else {
																					v279 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																					mBase = m.M
																					v280 = m.ExcPending
																					if v280 != 0 {
																						return int32(0)
																					} else {
																						if v279 == int32(-1) {
																							if v166 != 0 {
																								v313 = int32(-1)
																								m.G0 = v16 + int32(112)
																								return v313
																							} else {
																								F_my_free(m, v165)
																								mBase = m.M
																								v297 = m.ExcPending
																								if v297 != 0 {
																									return int32(0)
																								} else {
																									v313 = int32(-1)
																									m.G0 = v16 + int32(112)
																									return v313
																								}
																							}
																						} else {
																							v286 = F__ma_write_keypage(m, v16+int32(48), v202, int32(3))
																							mBase = m.M
																							v287 = m.ExcPending
																							if v287 != 0 {
																								return int32(0)
																							} else {
																								if v286 != 0 {
																									if v166 != 0 {
																										v313 = int32(-1)
																										m.G0 = v16 + int32(112)
																										return v313
																									} else {
																										F_my_free(m, v165)
																										mBase = m.M
																										v297 = m.ExcPending
																										if v297 != 0 {
																											return int32(0)
																										} else {
																											v313 = int32(-1)
																											m.G0 = v16 + int32(112)
																											return v313
																										}
																									}
																								} else {
																									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v197
																									if v166 == int32(0) {
																										F_my_free(m, v165)
																										mBase = m.M
																										v292 = m.ExcPending
																										if v292 != 0 {
																											return int32(0)
																										} else {
																											v313 = int32(1)
																											m.G0 = v16 + int32(112)
																											return v313
																										}
																									} else {
																										v313 = int32(1)
																										m.G0 = v16 + int32(112)
																										return v313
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
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
											v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v244
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
											v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
											v248 = v165 + v247
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v248 + v130
											F__ma_kpointer(m, l0, v248, v25)
											mBase = m.M
											v252 = m.ExcPending
											if v252 != 0 {
												return int32(0)
											} else {
												v255 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v25)
												mBase = m.M
												v256 = m.ExcPending
												if v256 != 0 {
													return int32(0)
												} else {
													if v255 != 0 {
														if v166 != 0 {
															v313 = int32(-1)
															m.G0 = v16 + int32(112)
															return v313
														} else {
															F_my_free(m, v165)
															mBase = m.M
															v297 = m.ExcPending
															if v297 != 0 {
																return int32(0)
															} else {
																v313 = int32(-1)
																m.G0 = v16 + int32(112)
																return v313
															}
														}
													} else {
														v262 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
														mBase = m.M
														v263 = m.ExcPending
														if v263 != 0 {
															return int32(0)
														} else {
															if v262 == int32(-1) {
																if v166 != 0 {
																	v313 = int32(-1)
																	m.G0 = v16 + int32(112)
																	return v313
																} else {
																	F_my_free(m, v165)
																	mBase = m.M
																	v297 = m.ExcPending
																	if v297 != 0 {
																		return int32(0)
																	} else {
																		v313 = int32(-1)
																		m.G0 = v16 + int32(112)
																		return v313
																	}
																}
															} else {
																v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																F__ma_kpointer(m, l0, v248, v266)
																mBase = m.M
																v268 = m.ExcPending
																if v268 != 0 {
																	return int32(0)
																} else {
																	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																	v272 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v271)
																	mBase = m.M
																	v273 = m.ExcPending
																	if v273 != 0 {
																		return int32(0)
																	} else {
																		if v272 != 0 {
																			if v166 != 0 {
																				v313 = int32(-1)
																				m.G0 = v16 + int32(112)
																				return v313
																			} else {
																				F_my_free(m, v165)
																				mBase = m.M
																				v297 = m.ExcPending
																				if v297 != 0 {
																					return int32(0)
																				} else {
																					v313 = int32(-1)
																					m.G0 = v16 + int32(112)
																					return v313
																				}
																			}
																		} else {
																			v279 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																			mBase = m.M
																			v280 = m.ExcPending
																			if v280 != 0 {
																				return int32(0)
																			} else {
																				if v279 == int32(-1) {
																					if v166 != 0 {
																						v313 = int32(-1)
																						m.G0 = v16 + int32(112)
																						return v313
																					} else {
																						F_my_free(m, v165)
																						mBase = m.M
																						v297 = m.ExcPending
																						if v297 != 0 {
																							return int32(0)
																						} else {
																							v313 = int32(-1)
																							m.G0 = v16 + int32(112)
																							return v313
																						}
																					}
																				} else {
																					v286 = F__ma_write_keypage(m, v16+int32(48), v202, int32(3))
																					mBase = m.M
																					v287 = m.ExcPending
																					if v287 != 0 {
																						return int32(0)
																					} else {
																						if v286 != 0 {
																							if v166 != 0 {
																								v313 = int32(-1)
																								m.G0 = v16 + int32(112)
																								return v313
																							} else {
																								F_my_free(m, v165)
																								mBase = m.M
																								v297 = m.ExcPending
																								if v297 != 0 {
																									return int32(0)
																								} else {
																									v313 = int32(-1)
																									m.G0 = v16 + int32(112)
																									return v313
																								}
																							}
																						} else {
																							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v197
																							if v166 == int32(0) {
																								F_my_free(m, v165)
																								mBase = m.M
																								v292 = m.ExcPending
																								if v292 != 0 {
																									return int32(0)
																								} else {
																									v313 = int32(1)
																									m.G0 = v16 + int32(112)
																									return v313
																								}
																							} else {
																								v313 = int32(1)
																								m.G0 = v16 + int32(112)
																								return v313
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
						v155 = v16 - (v141+int32(15))&int32(262128)
						m.G0 = v155
						v165 = v155
						v166 = int32(1)
						v167 = v131
						if v167 != 0 {
							base.MemoryFill(m, v165, int32(0), v167)
						} else {
						}
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
						v172 = int32(3)
						v174 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v170-v172)), 0, 1))) = uint8(v174)
						v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
						v180 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 45, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v176-int32(4))), 0, 1))) = uint8(v180)
						v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v182-v174)), 0, 1))) = uint8(v182)
						v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1380, 4)))
						v192 = int32(base.Ui32(v182) >> (uint(int32(8)) % 32))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v187-int32(2))), 0, 1))) = uint8(v192)
						v197 = F__ma_new(m, l0, v172, v16+int32(28))
						mBase = m.M
						v198 = m.ExcPending
						if v198 != 0 {
							return int32(0)
						} else {
							if v197 == int64(-1) {
								if v166 != 0 {
									v313 = int32(-1)
									m.G0 = v16 + int32(112)
									return v313
								} else {
									F_my_free(m, v165)
									mBase = m.M
									v297 = m.ExcPending
									if v297 != 0 {
										return int32(0)
									} else {
										v313 = int32(-1)
										m.G0 = v16 + int32(112)
										return v313
									}
								}
							} else {
								v201 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 28, 4)))
								v202 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v201)), 8, 4)))
								v204 = v16 + int32(48)
								v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 16, 8))) = v197
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4))) = v165
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4))) = v20
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 0, 4))) = l0
								v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1380, 4)))
								v212 = v165 + v211
								v215 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-int32(2))), 0, 1))))
								v218 = int32(1)
								v220 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v212-v218)), 0, 1))))
								v221 = v215<<(uint(int32(8))%32) | v220
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 28, 4))) = v221
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 24, 4))) = v221
								v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 1380, 4)))
								v228 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v165+v224-int32(3))), 0, 1))))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 36, 4))) = v228
								if v228&v218 != 0 {
									v233 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206)), 888, 4)))
									v234 = v233
								} else {
									v234 = int32(0)
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 32, 4))) = v234
								v236 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 1543, 1))))
								if v236 != 0 {
									v240 = F__ma_log_new(m, v16+int32(48), int32(1))
									mBase = m.M
									v241 = m.ExcPending
									if v241 != 0 {
										return int32(0)
									} else {
										if v240 != 0 {
											if v166 != 0 {
												v313 = int32(-1)
												m.G0 = v16 + int32(112)
												return v313
											} else {
												F_my_free(m, v165)
												mBase = m.M
												v297 = m.ExcPending
												if v297 != 0 {
													return int32(0)
												} else {
													v313 = int32(-1)
													m.G0 = v16 + int32(112)
													return v313
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
											v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v244
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
											v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
											v248 = v165 + v247
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v248 + v130
											F__ma_kpointer(m, l0, v248, v25)
											mBase = m.M
											v252 = m.ExcPending
											if v252 != 0 {
												return int32(0)
											} else {
												v255 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v25)
												mBase = m.M
												v256 = m.ExcPending
												if v256 != 0 {
													return int32(0)
												} else {
													if v255 != 0 {
														if v166 != 0 {
															v313 = int32(-1)
															m.G0 = v16 + int32(112)
															return v313
														} else {
															F_my_free(m, v165)
															mBase = m.M
															v297 = m.ExcPending
															if v297 != 0 {
																return int32(0)
															} else {
																v313 = int32(-1)
																m.G0 = v16 + int32(112)
																return v313
															}
														}
													} else {
														v262 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
														mBase = m.M
														v263 = m.ExcPending
														if v263 != 0 {
															return int32(0)
														} else {
															if v262 == int32(-1) {
																if v166 != 0 {
																	v313 = int32(-1)
																	m.G0 = v16 + int32(112)
																	return v313
																} else {
																	F_my_free(m, v165)
																	mBase = m.M
																	v297 = m.ExcPending
																	if v297 != 0 {
																		return int32(0)
																	} else {
																		v313 = int32(-1)
																		m.G0 = v16 + int32(112)
																		return v313
																	}
																}
															} else {
																v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																F__ma_kpointer(m, l0, v248, v266)
																mBase = m.M
																v268 = m.ExcPending
																if v268 != 0 {
																	return int32(0)
																} else {
																	v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
																	v272 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v271)
																	mBase = m.M
																	v273 = m.ExcPending
																	if v273 != 0 {
																		return int32(0)
																	} else {
																		if v272 != 0 {
																			if v166 != 0 {
																				v313 = int32(-1)
																				m.G0 = v16 + int32(112)
																				return v313
																			} else {
																				F_my_free(m, v165)
																				mBase = m.M
																				v297 = m.ExcPending
																				if v297 != 0 {
																					return int32(0)
																				} else {
																					v313 = int32(-1)
																					m.G0 = v16 + int32(112)
																					return v313
																				}
																			}
																		} else {
																			v279 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																			mBase = m.M
																			v280 = m.ExcPending
																			if v280 != 0 {
																				return int32(0)
																			} else {
																				if v279 == int32(-1) {
																					if v166 != 0 {
																						v313 = int32(-1)
																						m.G0 = v16 + int32(112)
																						return v313
																					} else {
																						F_my_free(m, v165)
																						mBase = m.M
																						v297 = m.ExcPending
																						if v297 != 0 {
																							return int32(0)
																						} else {
																							v313 = int32(-1)
																							m.G0 = v16 + int32(112)
																							return v313
																						}
																					}
																				} else {
																					v286 = F__ma_write_keypage(m, v16+int32(48), v202, int32(3))
																					mBase = m.M
																					v287 = m.ExcPending
																					if v287 != 0 {
																						return int32(0)
																					} else {
																						if v286 != 0 {
																							if v166 != 0 {
																								v313 = int32(-1)
																								m.G0 = v16 + int32(112)
																								return v313
																							} else {
																								F_my_free(m, v165)
																								mBase = m.M
																								v297 = m.ExcPending
																								if v297 != 0 {
																									return int32(0)
																								} else {
																									v313 = int32(-1)
																									m.G0 = v16 + int32(112)
																									return v313
																								}
																							}
																						} else {
																							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v197
																							if v166 == int32(0) {
																								F_my_free(m, v165)
																								mBase = m.M
																								v292 = m.ExcPending
																								if v292 != 0 {
																									return int32(0)
																								} else {
																									v313 = int32(1)
																									m.G0 = v16 + int32(112)
																									return v313
																								}
																							} else {
																								v313 = int32(1)
																								m.G0 = v16 + int32(112)
																								return v313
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
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 24, 4))) = int32(0)
									v244 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 16, 8))) = v244
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v20
									v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 46, 2))))
									v248 = v165 + v247
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4))) = v248 + v130
									F__ma_kpointer(m, l0, v248, v25)
									mBase = m.M
									v252 = m.ExcPending
									if v252 != 0 {
										return int32(0)
									} else {
										v255 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v25)
										mBase = m.M
										v256 = m.ExcPending
										if v256 != 0 {
											return int32(0)
										} else {
											if v255 != 0 {
												if v166 != 0 {
													v313 = int32(-1)
													m.G0 = v16 + int32(112)
													return v313
												} else {
													F_my_free(m, v165)
													mBase = m.M
													v297 = m.ExcPending
													if v297 != 0 {
														return int32(0)
													} else {
														v313 = int32(-1)
														m.G0 = v16 + int32(112)
														return v313
													}
												}
											} else {
												v262 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
												mBase = m.M
												v263 = m.ExcPending
												if v263 != 0 {
													return int32(0)
												} else {
													if v262 == int32(-1) {
														if v166 != 0 {
															v313 = int32(-1)
															m.G0 = v16 + int32(112)
															return v313
														} else {
															F_my_free(m, v165)
															mBase = m.M
															v297 = m.ExcPending
															if v297 != 0 {
																return int32(0)
															} else {
																v313 = int32(-1)
																m.G0 = v16 + int32(112)
																return v313
															}
														}
													} else {
														v266 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
														F__ma_kpointer(m, l0, v248, v266)
														mBase = m.M
														v268 = m.ExcPending
														if v268 != 0 {
															return int32(0)
														} else {
															v271 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 96, 8)))
															v272 = F_maria_rtree_set_key_mbr(m, l0, v16+int32(8), v271)
															mBase = m.M
															v273 = m.ExcPending
															if v273 != 0 {
																return int32(0)
															} else {
																if v272 != 0 {
																	if v166 != 0 {
																		v313 = int32(-1)
																		m.G0 = v16 + int32(112)
																		return v313
																	} else {
																		F_my_free(m, v165)
																		mBase = m.M
																		v297 = m.ExcPending
																		if v297 != 0 {
																			return int32(0)
																		} else {
																			v313 = int32(-1)
																			m.G0 = v16 + int32(112)
																			return v313
																		}
																	}
																} else {
																	v279 = F_maria_rtree_add_key(m, v16+int32(8), v16+int32(48), int32(0))
																	mBase = m.M
																	v280 = m.ExcPending
																	if v280 != 0 {
																		return int32(0)
																	} else {
																		if v279 == int32(-1) {
																			if v166 != 0 {
																				v313 = int32(-1)
																				m.G0 = v16 + int32(112)
																				return v313
																			} else {
																				F_my_free(m, v165)
																				mBase = m.M
																				v297 = m.ExcPending
																				if v297 != 0 {
																					return int32(0)
																				} else {
																					v313 = int32(-1)
																					m.G0 = v16 + int32(112)
																					return v313
																				}
																			}
																		} else {
																			v286 = F__ma_write_keypage(m, v16+int32(48), v202, int32(3))
																			mBase = m.M
																			v287 = m.ExcPending
																			if v287 != 0 {
																				return int32(0)
																			} else {
																				if v286 != 0 {
																					if v166 != 0 {
																						v313 = int32(-1)
																						m.G0 = v16 + int32(112)
																						return v313
																					} else {
																						F_my_free(m, v165)
																						mBase = m.M
																						v297 = m.ExcPending
																						if v297 != 0 {
																							return int32(0)
																						} else {
																							v313 = int32(-1)
																							m.G0 = v16 + int32(112)
																							return v313
																						}
																					}
																				} else {
																					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v197
																					if v166 == int32(0) {
																						F_my_free(m, v165)
																						mBase = m.M
																						v292 = m.ExcPending
																						if v292 != 0 {
																							return int32(0)
																						} else {
																							v313 = int32(1)
																							m.G0 = v16 + int32(112)
																							return v313
																						}
																					} else {
																						v313 = int32(1)
																						m.G0 = v16 + int32(112)
																						return v313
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
func F_maria_write_data_suffix(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int64
	_ = v43
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	v3 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	if l1 == v3 {
		v60 = v3
		m.G0 = v7 + int32(16)
		return v60
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 84, 4)))
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1480, 4)))
		if v13 != int32(2) {
			v60 = v3
			m.G0 = v7 + int32(16)
			return v60
		} else {
			v16 = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 11, 4))) = v16
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v16
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 852, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 848, 4)))
			if base.Ui32(v21+int32(7)) <= base.Ui32(v20) {
				v25 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 3, 4))) = v25
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v25
				v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 848, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 848, 4))) = v29 + int32(7)
				v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
				v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 101392, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 101392, 8))) = v43 + int64(7)
				v60 = int32(0)
				m.G0 = v7 + int32(16)
				return v60
			} else {
				v38 = F__my_b_write(m, v11+int32(808), v7+int32(8), int32(7))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return int32(0)
				} else {
					if v38 != 0 {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
						v49 = m.G1
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(368))), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 0, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v53
						F__ma_check_print_error(m, v48, int32(8638779), v7)
						mBase = m.M
						v57 = m.ExcPending
						if v57 != 0 {
							return int32(0)
						} else {
							v60 = int32(1)
							m.G0 = v7 + int32(16)
							return v60
						}
					} else {
						v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 88, 4)))
						v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 101392, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 101392, 8))) = v43 + int64(7)
						v60 = int32(0)
						m.G0 = v7 + int32(16)
						return v60
					}
				}
			}
		}
	}
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__mi_ck_real_delete(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int64
	_ = v10
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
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
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v60 int32
	_ = v60
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v82 int32
	_ = v82
	var v86 int64
	_ = v86
	var v93 int64
	_ = v93
	var v101 int64
	_ = v101
	var v107 int64
	_ = v107
	var v115 int64
	_ = v115
	var v125 int64
	_ = v125
	var v136 int64
	_ = v136
	var v152 int32
	_ = v152
	var v158 int32
	_ = v158
	var v166 int64
	_ = v166
	var v170 int64
	_ = v170
	var v173 int64
	_ = v173
	var v177 int64
	_ = v177
	var v181 int64
	_ = v181
	var v185 int64
	_ = v185
	var v188 int64
	_ = v188
	var v192 int64
	_ = v192
	var v196 int64
	_ = v196
	var v199 int64
	_ = v199
	var v203 int64
	_ = v203
	var v206 int64
	_ = v206
	var v209 int64
	_ = v209
	var v211 int64
	_ = v211
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	v9 = m.G0
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8)))
	if v10 == int64(-1) {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 4)))
		F_mi_report_error(m, int32(126), v15)
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			v20 = m.G1
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20+int32(368))), 0, 4)))
			v24 = int32(126)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4))) = v24
			m.G0 = v9
			return v24
		}
	} else {
		v29 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 10, 2))))
		v34 = v9 - (v29+int32(2431))&int32(131056)
		m.G0 = v34
		v37 = F__mi_fetch_keypage(m, l0, l1, v10, v34, int32(0))
		mBase = m.M
		v38 = m.ExcPending
		if v38 != 0 {
			return int32(0)
		} else {
			if v37 == int32(0) {
				m.G0 = v9
				return int32(-1)
			} else {
				v45 = int32(4)
				v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 1))))
				if v46 == v45 {
					v49 = int32(131137)
				} else {
					v49 = v45
				}
				v50 = F_d_search_1(m, l0, l1, v49, l2, l3, v10, v34)
				mBase = m.M
				v51 = m.ExcPending
				if v51 != 0 {
					return int32(0)
				} else {
					if int32(0) < v50 {
						if v50 == int32(2) {
							v56 = F__mi_enlarge_root(m, l0, l1, l2, l4)
							mBase = m.M
							v57 = m.ExcPending
							if v57 != 0 {
								return int32(0)
							} else {
								m.G0 = v9
								return v56
							}
						} else {
							v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 1, 1))))
							v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 1))))
							v66 = v60 | v61<<(uint(int32(8))%32)&int32(32512)
							if v61 < int32(0) {
								v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
								v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 300, 4)))
								if base.Ui32(v70+int32(3)) < base.Ui32(v66) {
									v221 = F__mi_write_keypage(m, l0, l1, v10, v34)
									mBase = m.M
									v222 = m.ExcPending
									if v222 != 0 {
										return int32(0)
									} else {
										v224 = v221
										m.G0 = v9
										return v224
									}
								} else {
									if v70 != 0 {
										v82 = v70 + v34 + int32(2) - v70
										switch v70 - int32(1) {
										case 0:
											v203 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
											v206 = v203 << (uint(int64(10)) % 64)
											v209 = v206
										case 1:
											v196 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
											v199 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1, 1))))
											v209 = v196<<(uint(int64(18))%64) | v199<<(uint(int64(10))%64)
										case 2:
											v185 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1, 1))))
											v188 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 1))))
											v192 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
											v209 = v185<<(uint(int64(18))%64) | v188<<(uint(int64(10))%64) | v192<<(uint(int64(26))%64)
										case 3:
											v170 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 2, 1))))
											v173 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 3, 1))))
											v177 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 1, 1))))
											v181 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
											v209 = v170<<(uint(int64(18))%64) | v173<<(uint(int64(10))%64) | v177<<(uint(int64(26))%64) | v181<<(uint(int64(34))%64)
										case 4:
											v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(1))), 0, 4)))
											v158 = int32(8)
											v166 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 1))))
											v209 = base.I64_extend_i32_u(int32(base.Ui32((v152^base.I32_rotr(v152, int32(16)))&int32(-16711936))>>(uint(v158)%32))^base.I32_rotr(v152, v158))<<(uint(int64(10))%64) | v166<<(uint(int64(42))%64)
										case 5:
											v115 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))))
											v125 = int64(8)
											v136 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82+int32(4))), 0, 2))))
											v209 = (v115<<(uint(int64(40))%64)&int64(280375465082880) | v115<<(uint(int64(24))%64)&int64(1095216660480) | (v115<<(uint(v125)%64)&int64(4278190080) | int64(base.Ui64(v115)>>(uint(v125)%64))&int64(16711680) | (v136<<(uint(v125)%64)&int64(65280) | int64(base.Ui64(v136<<(uint(int64(48))%64))>>(uint(int64(56))%64))))) << (uint(int64(10)) % 64)
										case 6:
											v86 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 0, 4))))
											v93 = int64(16)
											v101 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 4, 2))))
											v107 = int64(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v82)), 6, 1))))
											v209 = (v86<<(uint(int64(48))%64) | (v86<<(uint(int64(32))%64)&int64(280375465082880) | v86<<(uint(v93)%64)&int64(1095216660480)) | (v86&int64(4278190080) | v101<<(uint(v93)%64)&int64(16711680) | (v107 | v101&int64(65280)))) << (uint(int64(10)) % 64)
										default:
											v206 = int64(-1)
											v209 = v206
										}
										v211 = v209
									} else {
										v211 = int64(-1)
									}
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v211
									v213 = F__mi_dispose(m, l0, l1, v10)
									mBase = m.M
									v214 = m.ExcPending
									if v214 != 0 {
										return int32(0)
									} else {
										m.G0 = v9
										if v213 != 0 {
											v218 = int32(-1)
										} else {
											v218 = int32(0)
										}
										return v218
									}
								}
							} else {
								if base.Ui32(int32(3)) < base.Ui32(v66) {
									v221 = F__mi_write_keypage(m, l0, l1, v10, v34)
									mBase = m.M
									v222 = m.ExcPending
									if v222 != 0 {
										return int32(0)
									} else {
										v224 = v221
										m.G0 = v9
										return v224
									}
								} else {
									v211 = int64(-1)
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 8))) = v211
									v213 = F__mi_dispose(m, l0, l1, v10)
									mBase = m.M
									v214 = m.ExcPending
									if v214 != 0 {
										return int32(0)
									} else {
										m.G0 = v9
										if v213 != 0 {
											v218 = int32(-1)
										} else {
											v218 = int32(0)
										}
										return v218
									}
								}
							}
						}
					} else {
						v224 = v50
						m.G0 = v9
						return v224
					}
				}
			}
		}
	}
}
func F__mi_decrement_open_count(m *base.Module, l0 int32) {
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
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 640, 1))))
	if v13 != 0 {
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
		v15 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 640, 1))) = uint8(v15)
		v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
		if v18 == v15 {
			v22 = F_mi_lock_database(m, l0, int32(1))
			mBase = m.M
			v23 = m.ExcPending
			if v23 != 0 {
				return
			} else {
				v24 = v22
				v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4)))
				if v25 != 0 {
					v27 = v25 - int32(1)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = v27
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v27)
					v31 = int32(base.Ui32(v27) >> (uint(int32(8)) % 32))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v31)
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 592, 4)))
					v39 = F_my_pwrite(m, v33, v10+int32(14), int32(2), int64(24), int32(4))
					mBase = m.M
					v40 = m.ExcPending
					if v40 != 0 {
						return
					} else {
						if v24 != 0 {
							m.G0 = v10 + int32(16)
							return
						} else {
							v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
							if v44 != 0 {
								m.G0 = v10 + int32(16)
								return
							} else {
								v45 = F_mi_lock_database(m, l0, v14)
								mBase = m.M
								v46 = m.ExcPending
								if v46 != 0 {
									return
								} else {
									m.G0 = v10 + int32(16)
									return
								}
							}
						}
					}
				} else {
					if v24 != 0 {
						m.G0 = v10 + int32(16)
						return
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
						if v44 != 0 {
							m.G0 = v10 + int32(16)
							return
						} else {
							v45 = F_mi_lock_database(m, l0, v14)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return
							} else {
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				}
			}
		} else {
			v24 = int32(0)
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4)))
			if v25 != 0 {
				v27 = v25 - int32(1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 196, 4))) = v27
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 15, 1))) = uint8(v27)
				v31 = int32(base.Ui32(v27) >> (uint(int32(8)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 14, 1))) = uint8(v31)
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 592, 4)))
				v39 = F_my_pwrite(m, v33, v10+int32(14), int32(2), int64(24), int32(4))
				mBase = m.M
				v40 = m.ExcPending
				if v40 != 0 {
					return
				} else {
					if v24 != 0 {
						m.G0 = v10 + int32(16)
						return
					} else {
						v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
						if v44 != 0 {
							m.G0 = v10 + int32(16)
							return
						} else {
							v45 = F_mi_lock_database(m, l0, v14)
							mBase = m.M
							v46 = m.ExcPending
							if v46 != 0 {
								return
							} else {
								m.G0 = v10 + int32(16)
								return
							}
						}
					}
				}
			} else {
				if v24 != 0 {
					m.G0 = v10 + int32(16)
					return
				} else {
					v44 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 18893356, 0, 1))))
					if v44 != 0 {
						m.G0 = v10 + int32(16)
						return
					} else {
						v45 = F_mi_lock_database(m, l0, v14)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return
						} else {
							m.G0 = v10 + int32(16)
							return
						}
					}
				}
			}
		}
	} else {
		m.G0 = v10 + int32(16)
		return
	}
}
func F__mi_ft_segiterator_dummy_init(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4))) = l0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4))) = l1
	return
}
func F__mi_read_rnd_dynamic_record(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v40 int64
	_ = v40
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v54 int32
	_ = v54
	var v55 int64
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v102 int64
	_ = v102
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v134 int64
	_ = v134
	var v135 int64
	_ = v135
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v143 int64
	_ = v143
	var v145 int64
	_ = v145
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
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
	var v164 int64
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int64
	_ = v184
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v203 int64
	_ = v203
	var v204 int64
	_ = v204
	var v209 int32
	_ = v209
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v213 int32
	_ = v213
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v222 int32
	_ = v222
	var v223 int32
	_ = v223
	var v226 int32
	_ = v226
	var v229 int32
	_ = v229
	var v236 int64
	_ = v236
	var v237 int64
	_ = v237
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v247 int64
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v253 int32
	_ = v253
	var v256 int64
	_ = v256
	var v257 int32
	_ = v257
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v267 int32
	_ = v267
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v304 int32
	_ = v304
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v311 int32
	_ = v311
	var v316 int32
	_ = v316
	v5 = int32(0)
	v17 = m.G0
	v19 = v17 - int32(80)
	m.G0 = v19
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 344, 4)))
	if v23 != int32(2) {
		v30 = int32(1)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = int32(0)
	v34 = l0 + int32(180)
	v36 = l0 + int32(376)
	v40 = l2
	v41 = l3
	v44 = int32(1)
	v46 = v5
	v49 = v5
	v50 = v30
	goto L7
L2:
	;
	v26 = int32(0)
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 620, 4)))
	if v27 != 0 {
		v30 = v26
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 540, 4)))
	v30 = v26
	goto L1
L4:
	;
	m.G0 = v19 + int32(80)
	return v316
L5:
	;
	v300 = m.G1
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300+int32(368))), 0, 4)))
	goto L88
L6:
	;
	v286 = m.G1
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286+int32(368))), 0, 4)))
	goto L87
L7:
	;
	v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v55 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 40, 8)))
	if base.Ui64(v40) < base.Ui64(v55) {
		v77 = v50
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v257 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 308, 4))) = v257 | int32(130)
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 620, 4)))
	if v262 == int32(0) {
		goto L81
	} else {
		goto L82
	}
L9:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v78&int32(2) != 0 {
		goto L20
	} else {
		goto L21
	}
L10:
	;
	if v50 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 592, 4)))
	v62 = F_mi_state_info_read_dsk(m, v61, v21)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	v71 = m.G1
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v71+int32(368))), 0, 4)))
	goto L18
L14:
	;
	return int32(0)
L15:
	;
	if v62 != 0 {
		goto L6
	} else {
		goto L16
	}
L16:
	;
	v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v68 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 40, 8)))
	if base.Ui64(v40) < base.Ui64(v68) {
		v77 = int32(1)
		goto L9
	} else {
		goto L17
	}
L17:
	;
	goto L13
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v74)), 0, 4))) = int32(137)
	goto L5
L19:
	;
	v122 = F__mi_get_block_info(m, v19+int32(8), v119, v40)
	mBase = m.M
	v123 = m.ExcPending
	if v123 != 0 {
		goto L14
	} else {
		goto L32
	}
L20:
	;
	v85 = int32(0)
	v94 = F__mi_read_cache(m, v36, v19+int32(8), v40, int32(20), base.B2i32(v49 == v85)&base.B2i32(v41&int32(255) != v85)|int32(2))
	mBase = m.M
	v95 = m.ExcPending
	if v95 != 0 {
		goto L14
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if v78&int32(16) == int32(0) {
		goto L25
	} else {
		goto L26
	}
L23:
	;
	if v94 == int32(0) {
		v119 = int32(-1)
		goto L19
	} else {
		goto L24
	}
L24:
	;
	goto L6
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 508, 4))) = int32(1)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v119 = v118
	goto L19
L26:
	;
	v102 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	if base.Ui64(v40+int64(20)) <= base.Ui64(v102) {
		goto L25
	} else {
		goto L27
	}
L27:
	;
	v107 = F_my_b_flush_io_cache(m, v36, int32(1))
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L14
	} else {
		goto L28
	}
L28:
	;
	if v107 == int32(0) {
		goto L25
	} else {
		goto L29
	}
L29:
	;
	v111 = m.G1
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111+int32(368))), 0, 4)))
	goto L30
L30:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
	v316 = v115
	goto L4
L31:
	;
	if v250 != 0 {
		v40 = v256
		v41 = v248
		v44 = v250
		v46 = v252
		v49 = v253
		v50 = v77
		goto L7
	} else {
		goto L80
	}
L32:
	;
	if base.Ui32(int32(4)) <= base.Ui32(v122) {
		goto L33
	} else {
		goto L34
	}
L33:
	;
	if v122&int32(20) == int32(0) {
		goto L5
	} else {
		goto L36
	}
L34:
	;
	goto L35
L35:
	;
	if v49 != 0 {
		v159 = v44
		v160 = v46
		goto L42
	} else {
		goto L43
	}
L36:
	;
	if v41&int32(255) != 0 {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 72, 4))) = int32(0)
	v134 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	v135 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))))
	v248 = v41
	v250 = v44
	v252 = v46
	v253 = v49
	v256 = v134 + v135
	goto L31
L38:
	;
	goto L39
L39:
	;
	if v49 != 0 {
		goto L6
	} else {
		goto L40
	}
L40:
	;
	v137 = m.G1
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v137+int32(368))), 0, 4)))
	goto L41
L41:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v140)), 0, 4))) = int32(134)
	v143 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v143
	v145 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v143 + v145
	goto L5
L42:
	;
	v161 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	if base.Ui32(v159) < base.Ui32(v161) {
		goto L6
	} else {
		goto L50
	}
L43:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 280, 4)))
	if base.Ui32(v149) < base.Ui32(v148) {
		goto L6
	} else {
		goto L44
	}
L44:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = v40
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 312, 4)))
	if v152 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v153 = F_mi_alloc_rec_buff(m, l0, v148, v34)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L14
	} else {
		goto L48
	}
L46:
	;
	goto L47
L47:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 4)))
	v159 = v148
	v160 = v158
	goto L42
L48:
	;
	if v153 == int32(0) {
		goto L5
	} else {
		goto L49
	}
L49:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v159 = v157
	v160 = v153
	goto L42
L50:
	;
	v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	v166 = base.I32_wrap_i64(v164 - v40)
	v167 = int32(20) - v166
	if base.Ui32(v167) < base.Ui32(v161) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v169 = v167
	goto L53
L52:
	;
	v169 = v161
	goto L53
L53:
	;
	if v169 != 0 {
		goto L54
	} else {
		goto L55
	}
L54:
	;
	if v169 != 0 {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	v181 = v161
	v182 = v159
	v183 = v160
	v184 = v164
	goto L56
L56:
	;
	if v181 == int32(0) {
		goto L60
	} else {
		goto L61
	}
L57:
	;
	base.MemoryCopy(m, v160, v19+int32(8)+v166, v169)
	goto L59
L58:
	;
	goto L59
L59:
	;
	v174 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v175 = v174 - v169
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4))) = v175
	v181 = v175
	v182 = v159 - v169
	v183 = v169 + v160
	v184 = v164 + base.I64_extend_i32_u(v169)
	goto L56
L60:
	;
	if v49 == int32(0) {
		goto L77
	} else {
		goto L78
	}
L61:
	;
	v187 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
	if v187&int32(2) != 0 {
		goto L62
	} else {
		goto L63
	}
L62:
	;
	v190 = int32(0)
	v197 = F__mi_read_cache(m, v36, v183, v184, v181, base.B2i32(v49 == v190)&base.B2i32(v41&int32(255) != v190))
	mBase = m.M
	v198 = m.ExcPending
	if v198 != 0 {
		goto L14
	} else {
		goto L65
	}
L63:
	;
	goto L64
L64:
	;
	if v187&int32(16) == int32(0) {
		v212 = v181
		goto L67
	} else {
		goto L68
	}
L65:
	;
	if v197 != 0 {
		goto L6
	} else {
		goto L66
	}
L66:
	;
	goto L60
L67:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	v215 = F_my_read(m, v213, v183, v212, int32(4))
	mBase = m.M
	v216 = m.ExcPending
	if v216 != 0 {
		goto L14
	} else {
		goto L72
	}
L68:
	;
	v203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 8)))
	v204 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	if base.Ui64(v204+base.I64_extend_i32_u(v181)) <= base.Ui64(v203) {
		v212 = v181
		goto L67
	} else {
		goto L69
	}
L69:
	;
	v209 = F_my_b_flush_io_cache(m, v36, int32(1))
	mBase = m.M
	v210 = m.ExcPending
	if v210 != 0 {
		goto L14
	} else {
		goto L70
	}
L70:
	;
	if v209 != 0 {
		goto L5
	} else {
		goto L71
	}
L71:
	;
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v212 = v211
	goto L67
L72:
	;
	if v215 == int32(0) {
		goto L60
	} else {
		goto L73
	}
L73:
	;
	v219 = m.G1
	v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219+int32(368))), 0, 4)))
	goto L74
L74:
	;
	v223 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v222)), 0, 4)))
	if v223 != int32(175) {
		goto L5
	} else {
		goto L75
	}
L75:
	;
	v226 = m.G1
	v229 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226+int32(368))), 0, 4)))
	goto L76
L76:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v229)), 0, 4))) = int32(127)
	goto L5
L77:
	;
	v236 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 48, 8)))
	v237 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 36, 4))))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 8))) = v236 + v237
	v241 = int32(0)
	goto L79
L78:
	;
	v241 = v41
	goto L79
L79:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 32, 4)))
	v247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 56, 8)))
	v248 = v241
	v250 = v182 - v244
	v252 = v183 + v244
	v253 = v49 + int32(1)
	v256 = v247
	goto L31
L80:
	;
	goto L8
L81:
	;
	v266 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v267 = m.ExcPending
	if v267 != 0 {
		goto L14
	} else {
		goto L84
	}
L82:
	;
	goto L83
L83:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 28, 4)))
	v271 = F__mi_rec_unpack(m, l0, l1, v269, v270)
	mBase = m.M
	if v271 != int32(-1) {
		v316 = int32(0)
		goto L4
	} else {
		goto L85
	}
L84:
	;
	goto L83
L85:
	;
	v274 = m.G1
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v274+int32(368))), 0, 4)))
	goto L86
L86:
	;
	v278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v277)), 0, 4)))
	v316 = v278
	goto L4
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = int32(127)
	goto L5
L88:
	;
	v304 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v303)), 0, 4)))
	v306 = F__mi_writeinfo(m, l0, int32(0))
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L14
	} else {
		goto L89
	}
L89:
	;
	v308 = m.G1
	v311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308+int32(368))), 0, 4)))
	goto L90
L90:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v311)), 0, 4))) = v304
	v316 = v304
	goto L4
}
func F__mi_rec_unpack(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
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
	var v30 int32
	_ = v30
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v91 int32
	_ = v91
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v127 int32
	_ = v127
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v140 int32
	_ = v140
	var v147 int32
	_ = v147
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v177 int32
	_ = v177
	var v183 int32
	_ = v183
	var v188 int32
	_ = v188
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v200 int32
	_ = v200
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v212 int32
	_ = v212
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
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v237 int32
	_ = v237
	var v239 int32
	_ = v239
	var v244 int32
	_ = v244
	var v251 int32
	_ = v251
	var v273 int32
	_ = v273
	var v276 int32
	_ = v276
	var v283 int32
	_ = v283
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 276, 4)))
	if base.Ui32(l3) < base.Ui32(v19) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v283
L2:
	;
	v273 = m.G1
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v273+int32(368))), 0, 4)))
	goto L87
L3:
	;
	v21 = l2 + l3
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 268, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 316, 4)))
	v24 = l2 + v23
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 288, 4)))
	if v26 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	if v233 != l1+v22 {
		goto L2
	} else {
		goto L83
	}
L5:
	;
	v229 = v24
	v230 = v18
	v233 = l1
	v237 = int32(1)
	v239 = v25
	goto L4
L6:
	;
	goto L7
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 432, 4)))
	v38 = l2
	v40 = v24
	v44 = l1
	v46 = v19 - v23
	v48 = int32(1)
	v49 = v30
	v50 = v25
	goto L8
L8:
	;
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49+int32(4))), 0, 2))))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 0, 4)))
	switch v56 {
	case 0, 9:
		goto L11
	default:
		goto L12
	case 8:
		goto L13
	}
L9:
	;
	v224 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v229 = v213
	v230 = v224
	v233 = v220
	v237 = v218
	v239 = v219
	goto L4
L10:
	;
	v220 = v55 + v44
	v222 = v49 + int32(36)
	if base.Ui32(v222) < base.Ui32(v30+v26*int32(36)) {
		v38 = v212
		v40 = v213
		v44 = v220
		v46 = v217
		v48 = v218
		v49 = v222
		v50 = v219
		goto L8
	} else {
		goto L82
	}
L11:
	;
	if base.Ui32(v21-v40) < base.Ui32(v46) {
		goto L2
	} else {
		goto L78
	}
L12:
	;
	if v48&v50 != 0 {
		goto L31
	} else {
		goto L32
	}
L13:
	;
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v59 = v55 - int32(1)
	if base.Ui32(v59) <= base.Ui32(int32(255)) {
		goto L15
	} else {
		goto L16
	}
L14:
	;
	v85 = v84 + v83
	if base.Ui32(v21) < base.Ui32(v85) {
		goto L2
	} else {
		goto L23
	}
L15:
	;
	if base.Ui32(v59) < base.Ui32(v57) {
		goto L2
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if v57 != int32(255) {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 1))) = uint8(v57)
	v83 = v57
	v84 = v40 + int32(1)
	goto L14
L19:
	;
	v75 = v57
	v76 = int32(1)
	goto L21
L20:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	v70 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	v75 = v69 | v70<<(uint(int32(8))%32)
	v76 = int32(3)
	goto L21
L21:
	;
	if base.Ui32(v55-int32(2)) < base.Ui32(v75) {
		goto L2
	} else {
		goto L22
	}
L22:
	;
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 0, 2))) = uint16(v75)
	v83 = v75
	v84 = v40 + v76
	goto L14
L23:
	;
	if v83 != 0 {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	if base.Ui32(v59) < base.Ui32(int32(256)) {
		goto L27
	} else {
		goto L28
	}
L25:
	;
	goto L26
L26:
	;
	v212 = v38
	v213 = v85
	v217 = v46 - int32(1)
	v218 = v48
	v219 = v50
	goto L10
L27:
	;
	v91 = int32(1)
	goto L29
L28:
	;
	v91 = int32(2)
	goto L29
L29:
	;
	base.MemoryCopy(m, v44+v91, v84, v83)
	goto L26
L30:
	;
	v200 = v48 << (uint(int32(1)) % 32)
	if base.Ui32(v200) < base.Ui32(int32(256)) {
		v212 = v38
		v213 = v194
		v217 = v198
		v218 = v200
		v219 = v50
		goto L10
	} else {
		goto L77
	}
L31:
	;
	if base.Ui32(v56-int32(3)) <= base.Ui32(int32(1)) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L33
L33:
	;
	if v56 == int32(4) {
		goto L59
	} else {
		goto L60
	}
L34:
	;
	if v55 == int32(0) {
		v194 = v40
		v198 = v46
		goto L30
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	if base.Ui32(int32(2)) < base.Ui32(v56) {
		v194 = v40
		v198 = v46
		goto L30
	} else {
		goto L38
	}
L37:
	;
	base.MemoryFill(m, v44, int32(0), v55)
	v194 = v40
	v198 = v46
	goto L30
L38:
	;
	if base.Ui32(v55) < base.Ui32(int32(256)) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	if base.Ui32(v55) <= base.Ui32(v130) {
		goto L2
	} else {
		goto L45
	}
L40:
	;
	if v40 == v21 {
		goto L2
	} else {
		goto L44
	}
L41:
	;
	v109 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	if int32(0) <= v109 {
		goto L40
	} else {
		goto L42
	}
L42:
	;
	if base.Ui32(v21) <= base.Ui32(v40+int32(1)) {
		goto L2
	} else {
		goto L43
	}
L43:
	;
	v119 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	v129 = v40 + int32(2)
	v130 = v109&int32(127) | v119<<(uint(int32(7))%32)
	goto L39
L44:
	;
	v127 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v129 = v40 + int32(1)
	v130 = v127
	goto L39
L45:
	;
	v133 = v46 - int32(1)
	if base.Ui32(v21-v129) < base.Ui32(v130+v133) {
		goto L2
	} else {
		goto L46
	}
L46:
	;
	if v56 == int32(1) {
		goto L48
	} else {
		goto L49
	}
L47:
	;
	v194 = v130 + v129
	v198 = v133
	goto L30
L48:
	;
	if v130 != 0 {
		goto L51
	} else {
		goto L52
	}
L49:
	;
	goto L50
L50:
	;
	v147 = v55 - v130
	if v147 != 0 {
		goto L55
	} else {
		goto L56
	}
L51:
	;
	base.MemoryCopy(m, v44, v129, v130)
	goto L53
L52:
	;
	goto L53
L53:
	;
	v140 = v55 - v130
	if v140 == int32(0) {
		goto L47
	} else {
		goto L54
	}
L54:
	;
	base.MemoryFill(m, v130+v44, int32(32), v140)
	v194 = v130 + v129
	v198 = v133
	goto L30
L55:
	;
	base.MemoryFill(m, v44, int32(32), v147)
	goto L57
L56:
	;
	goto L57
L57:
	;
	if v130 == int32(0) {
		goto L47
	} else {
		goto L58
	}
L58:
	;
	base.MemoryCopy(m, v55+v44-v130, v129, v130)
	goto L47
L59:
	;
	v160 = v55 - int32(8)
	switch v55 - int32(9) {
	case 0:
		goto L66
	case 1:
		goto L65
	case 2:
		goto L64
	case 3:
		goto L63
	default:
		v174 = int32(0)
		goto L62
	}
L60:
	;
	goto L61
L61:
	;
	v188 = v46 - base.B2i32(base.Ui32(v56) < base.Ui32(int32(3)))
	if base.Ui32(v21-v40) < base.Ui32(v188+v55) {
		goto L2
	} else {
		goto L73
	}
L62:
	;
	v175 = v21 - v40
	if base.Ui32(v175) < base.Ui32(v160) {
		goto L2
	} else {
		goto L67
	}
L63:
	;
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4)))
	v174 = v173
	goto L62
L64:
	;
	v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	v169 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40+int32(2))), 0, 1))))
	v174 = v166 | v169<<(uint(int32(16))%32)
	goto L62
L65:
	;
	v165 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 2))))
	v174 = v165
	goto L62
L66:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v174 = v164
	goto L62
L67:
	;
	v177 = v175 - v160
	if base.Ui32(v177) < base.Ui32(v174) {
		goto L2
	} else {
		goto L68
	}
L68:
	;
	if base.Ui32(v177-v174) < base.Ui32(v46) {
		goto L2
	} else {
		goto L69
	}
L69:
	;
	if v160 != 0 {
		goto L70
	} else {
		goto L71
	}
L70:
	;
	base.MemoryCopy(m, v44, v40, v160)
	goto L72
L71:
	;
	goto L72
L72:
	;
	v183 = v40 + v160
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+v44)), 0, 4))) = v183
	v194 = v183 + v174
	v198 = v46
	goto L30
L73:
	;
	if v55 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	base.MemoryCopy(m, v44, v40, v55)
	goto L76
L75:
	;
	goto L76
L76:
	;
	v194 = v40 + v55
	v198 = v188
	goto L30
L77:
	;
	v203 = int32(1)
	v204 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38)), 1, 1))))
	v212 = v38 + v203
	v213 = v194
	v217 = v198
	v218 = v203
	v219 = v204
	goto L10
L78:
	;
	if v55 != 0 {
		goto L79
	} else {
		goto L80
	}
L79:
	;
	base.MemoryCopy(m, v44, v40, v55)
	goto L81
L80:
	;
	goto L81
L81:
	;
	v212 = v38
	v213 = v40 + v55
	v217 = v46 - v55
	v218 = v48
	v219 = v50
	goto L10
L82:
	;
	goto L9
L83:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 520, 4)))
	if v229+base.B2i32(v244 != int32(0)) != v21 {
		goto L2
	} else {
		goto L84
	}
L84:
	;
	if v237 == int32(1) {
		v283 = l3
		goto L1
	} else {
		goto L85
	}
L85:
	;
	v251 = int32(0)
	if v239&(v251-v237) == v251 {
		v283 = l3
		goto L1
	} else {
		goto L86
	}
L86:
	;
	goto L2
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v276)), 0, 4))) = int32(127)
	v283 = int32(-1)
	goto L1
}
func F__mi_write_dynamic_record(m *base.Module, l0 int32, l1 int32) int32 {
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
	var v9 int32
	_ = v9
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v4 = F__mi_rec_pack(m, l0, v3, l1)
	mBase = m.M
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 180, 4)))
	v6 = F_write_dynamic_record_1(m, l0, v5, v4)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		return int32(0)
	} else {
		return v6
	}
}
func F_mi_alloc_rec_buff(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	v4 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if v12 == v4 {
		v26 = v4
		v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4)))
		if l1 != int32(-1) {
			v48 = l1
			v51 = int32(0)
			v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997496, 0, 4)))
			v57 = v27 & int32(1)
			if v57 != 0 {
				v58 = int32(-24)
			} else {
				v58 = v51
			}
			if v12 != 0 {
				v60 = v58
			} else {
				v60 = int32(0)
			}
			if v57 != 0 {
				v64 = int32(96)
			} else {
				v64 = int32(0)
			}
			v69 = F_my_realloc(m, v12+v60, v48+v64+int32(8), int32(64))
			mBase = m.M
			v72 = m.ExcPending
			if v72 != 0 {
				return int32(0)
			} else {
				if v69 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v48
					if v57 != 0 {
						v76 = int32(24)
					} else {
						v76 = int32(0)
					}
					v77 = v69 + v76
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
					v79 = v77
				} else {
					v79 = v51
				}
				return v79
			}
		} else {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 272, 4)))
			if v27&int32(4) != 0 {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4)))
				if base.Ui32(v33) < base.Ui32(v30) {
					v35 = v30
				} else {
					v35 = v33
				}
				v36 = v35
			} else {
				v36 = v30
			}
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 324, 4)))
			if base.Ui32(v38) < base.Ui32(v36) {
				v40 = v36
			} else {
				v40 = v38
			}
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 580, 4)))
			if base.Ui32(v41) < base.Ui32(v40) {
				v43 = v40
			} else {
				v43 = v41
			}
			if v12 == int32(0) {
				v48 = v43
				v51 = int32(0)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997496, 0, 4)))
				v57 = v27 & int32(1)
				if v57 != 0 {
					v58 = int32(-24)
				} else {
					v58 = v51
				}
				if v12 != 0 {
					v60 = v58
				} else {
					v60 = int32(0)
				}
				if v57 != 0 {
					v64 = int32(96)
				} else {
					v64 = int32(0)
				}
				v69 = F_my_realloc(m, v12+v60, v48+v64+int32(8), int32(64))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					if v69 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v48
						if v57 != 0 {
							v76 = int32(24)
						} else {
							v76 = int32(0)
						}
						v77 = v69 + v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
						v79 = v77
					} else {
						v79 = v51
					}
					return v79
				}
			} else {
				if v43 != v26 {
					v48 = v43
					v51 = int32(0)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997496, 0, 4)))
					v57 = v27 & int32(1)
					if v57 != 0 {
						v58 = int32(-24)
					} else {
						v58 = v51
					}
					if v12 != 0 {
						v60 = v58
					} else {
						v60 = int32(0)
					}
					if v57 != 0 {
						v64 = int32(96)
					} else {
						v64 = int32(0)
					}
					v69 = F_my_realloc(m, v12+v60, v48+v64+int32(8), int32(64))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v69 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v48
							if v57 != 0 {
								v76 = int32(24)
							} else {
								v76 = int32(0)
							}
							v77 = v69 + v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
							v79 = v77
						} else {
							v79 = v51
						}
						return v79
					}
				} else {
					return v12
				}
			}
		}
	} else {
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4)))
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+(int32(0)-v16&int32(1))&int32(-24))), 0, 4)))
		if base.Ui32(v23) < base.Ui32(l1) {
			v26 = v23
			v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 560, 4)))
			if l1 != int32(-1) {
				v48 = l1
				v51 = int32(0)
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997496, 0, 4)))
				v57 = v27 & int32(1)
				if v57 != 0 {
					v58 = int32(-24)
				} else {
					v58 = v51
				}
				if v12 != 0 {
					v60 = v58
				} else {
					v60 = int32(0)
				}
				if v57 != 0 {
					v64 = int32(96)
				} else {
					v64 = int32(0)
				}
				v69 = F_my_realloc(m, v12+v60, v48+v64+int32(8), int32(64))
				mBase = m.M
				v72 = m.ExcPending
				if v72 != 0 {
					return int32(0)
				} else {
					if v69 != 0 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v48
						if v57 != 0 {
							v76 = int32(24)
						} else {
							v76 = int32(0)
						}
						v77 = v69 + v76
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
						v79 = v77
					} else {
						v79 = v51
					}
					return v79
				}
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 272, 4)))
				if v27&int32(4) != 0 {
					v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 568, 4)))
					if base.Ui32(v33) < base.Ui32(v30) {
						v35 = v30
					} else {
						v35 = v33
					}
					v36 = v35
				} else {
					v36 = v30
				}
				v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 324, 4)))
				if base.Ui32(v38) < base.Ui32(v36) {
					v40 = v36
				} else {
					v40 = v38
				}
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 580, 4)))
				if base.Ui32(v41) < base.Ui32(v40) {
					v43 = v40
				} else {
					v43 = v41
				}
				if v12 == int32(0) {
					v48 = v43
					v51 = int32(0)
					v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997496, 0, 4)))
					v57 = v27 & int32(1)
					if v57 != 0 {
						v58 = int32(-24)
					} else {
						v58 = v51
					}
					if v12 != 0 {
						v60 = v58
					} else {
						v60 = int32(0)
					}
					if v57 != 0 {
						v64 = int32(96)
					} else {
						v64 = int32(0)
					}
					v69 = F_my_realloc(m, v12+v60, v48+v64+int32(8), int32(64))
					mBase = m.M
					v72 = m.ExcPending
					if v72 != 0 {
						return int32(0)
					} else {
						if v69 != 0 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v48
							if v57 != 0 {
								v76 = int32(24)
							} else {
								v76 = int32(0)
							}
							v77 = v69 + v76
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
							v79 = v77
						} else {
							v79 = v51
						}
						return v79
					}
				} else {
					if v43 != v26 {
						v48 = v43
						v51 = int32(0)
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18997496, 0, 4)))
						v57 = v27 & int32(1)
						if v57 != 0 {
							v58 = int32(-24)
						} else {
							v58 = v51
						}
						if v12 != 0 {
							v60 = v58
						} else {
							v60 = int32(0)
						}
						if v57 != 0 {
							v64 = int32(96)
						} else {
							v64 = int32(0)
						}
						v69 = F_my_realloc(m, v12+v60, v48+v64+int32(8), int32(64))
						mBase = m.M
						v72 = m.ExcPending
						if v72 != 0 {
							return int32(0)
						} else {
							if v69 != 0 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 4))) = v48
								if v57 != 0 {
									v76 = int32(24)
								} else {
									v76 = int32(0)
								}
								v77 = v69 + v76
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v77
								v79 = v77
							} else {
								v79 = v51
							}
							return v79
						}
					} else {
						return v12
					}
				}
			}
		} else {
			return v12
		}
	}
}
func F_mi_get_status(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v13 int32
	_ = v13
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v15 int64
	_ = v15
	var v27 int32
	_ = v27
	v2 = l1
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10, v10__h = base.Simd_p_v128_load_rng(m, v8, int32(64), int32(32), int32(48))
	v11 = int32(48)
	v12, v12__h = base.Simd_p_v128_load_nc(m, v8, v11)
	v13 = int32(32)
	v14, v14__h = base.Simd_p_v128_load_nc(m, v8, v13)
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l0 + int32(8)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v15
	base.Simd_p_v128_store(m, l0, int32(16), v14, v14__h)
	base.Simd_p_v128_store(m, l0, v13, v12, v12__h)
	base.Simd_p_v128_store(m, l0, v11, v10, v10__h)
	if v2 != 0 {
		v27 = int32(1)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 76, 1))) = uint8(v27)
	} else {
	}
	return int32(0)
}
func F_mi_status(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int64
	_ = v15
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
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v44 int32
	_ = v44
	var v45 int64
	_ = v45
	var v47 int32
	_ = v47
	var v48 int64
	_ = v48
	var v50 int32
	_ = v50
	var v51 int64
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v56 int32
	_ = v56
	var v58 int64
	_ = v58
	var v63 int64
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v73 int32
	_ = v73
	var v75 int64
	_ = v75
	var v79 int32
	_ = v79
	var v81 int64
	_ = v81
	var v83 int32
	_ = v83
	var v84 int64
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v107 int64
	_ = v107
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int64
	_ = v114
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v129 int64
	_ = v129
	var v131 int64
	_ = v131
	var v134 int64
	_ = v134
	v10 = m.G0
	v12 = v10 - int32(144)
	m.G0 = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v15
	if l2 == int32(1) {
		m.G0 = v12 + int32(144)
		return
	} else {
		if l2&int32(2) == int32(0) {
			v24 = v14 + int32(764)
			v25 = F___pthread_mutex_lock(m, v24)
			mBase = m.M
			v26 = int32(0)
			v28 = F__mi_readinfo(m, l0, v26, v26)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 620, 4)))
				if v31 == int32(0) {
					v35 = F__mi_writeinfo(m, l0, int32(0))
					mBase = m.M
					v36 = m.ExcPending
					if v36 != 0 {
						return
					} else {
						v37 = F___pthread_mutex_unlock(m, v24)
						mBase = m.M
						if l2&int32(16) != 0 {
							v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v42
							v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v45
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v48
							v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v51
							v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
							v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v54
							v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = v56
							v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v58
							if v42 != int64(0) {
								v63 = base.I64_div_u_s(v51-v48, v42)
								v66 = base.I32_wrap_i64(v63)
							} else {
								v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 564, 4)))
								v66 = v65
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v66
						} else {
						}
						if l2&int32(32) != 0 {
							v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v73
							v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v75
						} else {
						}
						if l2&int32(8) != 0 {
							v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 268, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v79
							v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v81
							v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 232, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v84
							v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v86
							v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v88
							v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v90
							v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 296, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v92
							v94 = int32(0)
							v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 1))))
							if v95&int32(5) == v94 {
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 272, 4)))
								v101 = v100
							} else {
								v101 = v94
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))) = int32(-1)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v101
							v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v105
							v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v107
							v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 460, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v109
							v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v111
						} else {
						}
						v114 = int64(0)
						if l2&int32(4) == int32(0) {
							v122 = v114
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
							v120 = F_fstat(m, v119, v12)
							mBase = m.M
							if v120 != 0 {
								v122 = v114
							} else {
								v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
								v122 = v121
							}
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = v122
						if l2&int32(64) == int32(0) {
						} else {
							v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 8)))
							v131 = v129 + int64(1)
							if v131 == int64(0) {
								v134 = int64(-1)
							} else {
								v134 = v131
							}
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v134
						}
						m.G0 = v12 + int32(144)
						return
					}
				} else {
					v37 = F___pthread_mutex_unlock(m, v24)
					mBase = m.M
					if l2&int32(16) != 0 {
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v42
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v45
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v48
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v51
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
						v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v54
						v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = v56
						v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v58
						if v42 != int64(0) {
							v63 = base.I64_div_u_s(v51-v48, v42)
							v66 = base.I32_wrap_i64(v63)
						} else {
							v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 564, 4)))
							v66 = v65
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v66
					} else {
					}
					if l2&int32(32) != 0 {
						v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v73
						v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v75
					} else {
					}
					if l2&int32(8) != 0 {
						v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 268, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v79
						v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v81
						v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 232, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v84
						v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v86
						v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v88
						v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v90
						v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 296, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v92
						v94 = int32(0)
						v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 1))))
						if v95&int32(5) == v94 {
							v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 272, 4)))
							v101 = v100
						} else {
							v101 = v94
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))) = int32(-1)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v101
						v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v105
						v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v107
						v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 460, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v109
						v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v111
					} else {
					}
					v114 = int64(0)
					if l2&int32(4) == int32(0) {
						v122 = v114
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
						v120 = F_fstat(m, v119, v12)
						mBase = m.M
						if v120 != 0 {
							v122 = v114
						} else {
							v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
							v122 = v121
						}
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = v122
					if l2&int32(64) == int32(0) {
					} else {
						v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 8)))
						v131 = v129 + int64(1)
						if v131 == int64(0) {
							v134 = int64(-1)
						} else {
							v134 = v131
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v134
					}
					m.G0 = v12 + int32(144)
					return
				}
			}
		} else {
			if l2&int32(16) != 0 {
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v42
				v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v44)), 8, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 8))) = v45
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v48 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 72, 8))) = v48
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v51 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 40, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 8))) = v51
				v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v54 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 32, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 8))) = v54
				v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 18, 1))))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = v56
				v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 184, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 144, 8))) = v58
				if v42 != int64(0) {
					v63 = base.I64_div_u_s(v51-v48, v42)
					v66 = base.I32_wrap_i64(v63)
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 564, 4)))
					v66 = v65
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 84, 4))) = v66
			} else {
			}
			if l2&int32(32) != 0 {
				v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 340, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 120, 4))) = v73
				v75 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8))) = v75
			} else {
			}
			if l2&int32(8) != 0 {
				v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 268, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 4))) = v79
				v81 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 224, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 8))) = v81
				v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v84 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v83)), 232, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 8))) = v84
				v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 128, 4))) = v86
				v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 4))) = v88
				v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 168, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 136, 8))) = v90
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 296, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 160, 4))) = v92
				v94 = int32(0)
				v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 560, 1))))
				if v95&int32(5) == v94 {
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 272, 4)))
					v101 = v100
				} else {
					v101 = v94
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 124, 4))) = int32(-1)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 164, 4))) = v101
				v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 120, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 168, 4))) = v105
				v107 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 152, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 8))) = v107
				v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 460, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4))) = v109
				v111 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 464, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v111
			} else {
			}
			v114 = int64(0)
			if l2&int32(4) == int32(0) {
				v122 = v114
			} else {
				v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
				v120 = F_fstat(m, v119, v12)
				mBase = m.M
				if v120 != 0 {
					v122 = v114
				} else {
					v121 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 88, 8)))
					v122 = v121
				}
			}
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 152, 8))) = v122
			if l2&int32(64) == int32(0) {
			} else {
				v129 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 96, 8)))
				v131 = v129 + int64(1)
				if v131 == int64(0) {
					v134 = int64(-1)
				} else {
					v134 = v131
				}
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v134
			}
			m.G0 = v12 + int32(144)
			return
		}
	}
}
func F_mi_unique_hash(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v107 int32
	_ = v107
	var v113 int32
	_ = v113
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v123 int32
	_ = v123
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v141 int32
	_ = v141
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v178 int32
	_ = v178
	var v180 int32
	_ = v180
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v188 int32
	_ = v188
	var v189 int32
	_ = v189
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v212 int32
	_ = v212
	v3 = int32(0)
	v11 = m.G0
	v13 = v11 - int32(32)
	m.G0 = v13
	base.Simd_p_fx5(m, v13)
	goto L1
L1:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v25) < base.Ui32(v26) {
		goto L2
	} else {
		goto L3
	}
L2:
	;
	v32 = v25
	v35 = v3
	goto L5
L3:
	;
	v212 = v3
	goto L4
L4:
	;
	m.G0 = v13 + int32(32)
	return v212
L5:
	;
	v38 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 16, 2))))
	v39 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 20, 1))))
	v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 21, 1))))
	if v40 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v212 = v198
	goto L4
L7:
	;
	v202 = v32 + int32(24)
	v203 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v202) < base.Ui32(v203) {
		v32 = v202
		v35 = v198
		goto L5
	} else {
		goto L58
	}
L8:
	;
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
	v54 = l1 + v53
	v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 14, 2))))
	if v55&int32(8) != 0 {
		goto L12
	} else {
		goto L13
	}
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 4)))
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v43)), 0, 1))))
	if v45&v40 == int32(0) {
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v198 = base.I32_rotl(v35, int32(8)) + int32(511)
	goto L7
L11:
	;
	if int32(1)<<(uint(v39)%32)&int32(163842) != 0 {
		goto L38
	} else {
		goto L39
	}
L12:
	;
	v58 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 22, 1))))
	if v58 == int32(1) {
		goto L16
	} else {
		goto L17
	}
L13:
	;
	goto L14
L14:
	;
	if v55&int32(32) == int32(0) {
		v97 = v38
		v98 = v54
		goto L11
	} else {
		goto L22
	}
L15:
	;
	if base.Ui32(v63) < base.Ui32(v38) {
		goto L19
	} else {
		goto L20
	}
L16:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v63 = v61
	goto L15
L17:
	;
	goto L18
L18:
	;
	v62 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	v63 = v62
	goto L15
L19:
	;
	v65 = v63
	goto L21
L20:
	;
	v65 = v38
	goto L21
L21:
	;
	v97 = v65
	v98 = v54 + v58
	goto L11
L22:
	;
	v71 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 22, 1))))
	switch v71 - int32(1) {
	case 0:
		goto L28
	case 1:
		goto L27
	case 2:
		goto L26
	case 3:
		goto L25
	default:
		v85 = int32(0)
		goto L24
	}
L23:
	;
	if base.Ui32(v87) < base.Ui32(v38) {
		goto L29
	} else {
		goto L30
	}
L24:
	;
	v87 = v85
	goto L23
L25:
	;
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 4)))
	v85 = v84
	goto L24
L26:
	;
	v77 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(2))), 0, 1))))
	v87 = v77 | v80<<(uint(int32(16))%32)
	goto L23
L27:
	;
	v76 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 2))))
	v87 = v76
	goto L23
L28:
	;
	v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54)), 0, 1))))
	v87 = v75
	goto L23
L29:
	;
	v89 = v87
	goto L31
L30:
	;
	v89 = v38
	goto L31
L31:
	;
	if v38 != 0 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	v90 = v89
	goto L34
L33:
	;
	v90 = v87
	goto L34
L34:
	;
	v91 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 22, 1))))
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+v91)), 0, 4)))
	if v93 != 0 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	v95 = v93
	goto L37
L36:
	;
	v95 = int32(8951523)
	goto L37
L37:
	;
	v97 = v90
	v98 = v95
	goto L11
L38:
	;
	v107 = base.B2i32(base.Ui32(v39) <= base.Ui32(int32(17)))
	goto L40
L39:
	;
	v107 = int32(0)
	goto L40
L40:
	;
	if v107 == int32(0) {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	if v97 == int32(0) {
		v198 = v35
		goto L7
	} else {
		goto L44
	}
L42:
	;
	goto L43
L43:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 108, 4)))
	v184 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 36, 4)))
	m.T0[v184].(func(*base.Module, int32, int32, int32, int32))(m, v13, v182, v98, v97)
	mBase = m.M
	v188 = m.ExcPending
	if v188 != 0 {
		goto L56
	} else {
		goto L57
	}
L44:
	;
	v113 = v97 & int32(3)
	if v113 == int32(0) {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	if base.Ui32(v97) < base.Ui32(int32(4)) {
		v198 = v141
		goto L7
	} else {
		goto L52
	}
L46:
	;
	v137 = v98
	v141 = v35
	goto L45
L47:
	;
	goto L48
L48:
	;
	v118 = v113
	v119 = v98
	v123 = v35
	goto L49
L49:
	;
	v126 = int32(1)
	v127 = v119 + v126
	v128 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v119)), 0, 1))))
	v131 = v128 + base.I32_rotl(v123, int32(8))
	v133 = v118 - v126
	if v133 != 0 {
		v118 = v133
		v119 = v127
		v123 = v131
		goto L49
	} else {
		goto L51
	}
L50:
	;
	v137 = v127
	v141 = v131
	goto L45
L51:
	;
	goto L50
L52:
	;
	v150 = v137
	v154 = v141
	goto L53
L53:
	;
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(3))), 0, 1))))
	v162 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(2))), 0, 1))))
	v165 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150+int32(1))), 0, 1))))
	v166 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 1))))
	v167 = int32(8)
	v178 = v159 + base.I32_rotl(v162+base.I32_rotl(v165+base.I32_rotl(v166+base.I32_rotl(v154, v167), v167), v167), v167)
	v180 = v150 + int32(4)
	if v180 != v97+v98 {
		v150 = v180
		v154 = v178
		goto L53
	} else {
		goto L55
	}
L54:
	;
	v198 = v178
	goto L7
L55:
	;
	goto L54
L56:
	;
	return int32(0)
L57:
	;
	v189 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v198 = v189 ^ v35
	goto L7
L58:
	;
	goto L6
}
func F_mi_update_status(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v9 int64
	_ = v9
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if v4 == l0+int32(8) {
		v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 48, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 72, 8))) = v9
		base.Simd_p_fx92(m, v4, v8)
		v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 160, 4)))
		v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 544, 4)))
		m.T0[v25].(func(*base.Module, int32))(m, v23)
		mBase = m.M
		v27 = m.ExcPending
		if v27 != 0 {
			return
		} else {
			v29 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v29)
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31 + int32(24)
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
			if v35&int32(16) != 0 {
				v40 = F_end_io_cache(m, l0+int32(376))
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					if v40 != 0 {
						v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 464, 4)))
						F_mi_report_error(m, int32(126), v44)
						mBase = m.M
						v46 = m.ExcPending
						if v46 != 0 {
							return
						} else {
							v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
							v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))))
							v50 = v48 | int32(2)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))) = uint8(v50)
							F__mi_report_crashed(m, l0, int32(8706860), int32(354))
							mBase = m.M
							v55 = m.ExcPending
							if v55 != 0 {
								return
							} else {
								v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v57 & int32(-17)
								return
							}
						}
					} else {
						v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v57 & int32(-17)
						return
					}
				}
			} else {
				return
			}
		}
	} else {
		v29 = int32(0)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 546, 1))) = uint8(v29)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v31 + int32(24)
		v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 1))))
		if v35&int32(16) != 0 {
			v40 = F_end_io_cache(m, l0+int32(376))
			mBase = m.M
			v41 = m.ExcPending
			if v41 != 0 {
				return
			} else {
				if v40 != 0 {
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 464, 4)))
					F_mi_report_error(m, int32(126), v44)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
						v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))))
						v50 = v48 | int32(2)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 200, 1))) = uint8(v50)
						F__mi_report_crashed(m, l0, int32(8706860), int32(354))
						mBase = m.M
						v55 = m.ExcPending
						if v55 != 0 {
							return
						} else {
							v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v57 & int32(-17)
							return
						}
					}
				} else {
					v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v57 & int32(-17)
					return
				}
			}
		} else {
			return
		}
	}
}
func F_mi_yield_and_check_if_killed(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v95 int32
	_ = v95
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v114 int32
	_ = v114
	var v123 int32
	_ = v123
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18542168, 0, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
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
	if v5 != 0 {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 224, 8))) = int64(-1)
	v11 = m.G1
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11+int32(368))), 0, 4)))
	goto L6
L4:
	;
	goto L5
L5:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 644, 1))))
	if v20 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = int32(188)
	return int32(1)
L7:
	;
	v22 = l1 * int32(36)
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 792, 4)))
	v24 = v22 + v23
	goto L11
L8:
	;
	goto L9
L9:
	;
	return int32(0)
L10:
	;
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 792, 4)))
	v58 = v57 + v22
	v61 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v61 != int32(10) {
		goto L24
	} else {
		goto L25
	}
L11:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 4)))
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
	v36 = int32(1)
	v40 = v35 & int32(2147483647)
	if v40 != v36 {
		goto L13
	} else {
		goto L14
	}
L12:
	;
	if v47 != 0 {
		goto L20
	} else {
		goto L21
	}
L13:
	;
	v43 = v35 - v36
	goto L15
L14:
	;
	v43 = int32(0)
	goto L15
L15:
	;
	if v40 != int32(2147483647) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v47 = v43
	goto L18
L17:
	;
	v47 = int32(0)
	goto L18
L18:
	;
	v49 = base.AtomicRmwCmpxchg32(m, v24, int32(0), v35, v47)
	if v49 != v35 {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	goto L10
L21:
	;
	v51 = int32(0)
	if base.B2i32(v34 == v51)&base.B2i32(v51 <= v35) != 0 {
		goto L20
	} else {
		goto L22
	}
L22:
	;
	F___wasilibc_futex_wake_wasix(m, v24, v40)
	mBase = m.M
	goto L20
L23:
	;
	goto L9
L24:
	;
	goto L23
L25:
	;
	v66 = int32(-100)
	goto L26
L26:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v68 == int32(0) {
		goto L28
	} else {
		goto L29
	}
L27:
	;
	v81 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v81 != int32(10) {
		goto L24
	} else {
		goto L34
	}
L28:
	;
	goto L27
L29:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v71 != 0 {
		goto L28
	} else {
		goto L30
	}
L30:
	;
	v72 = base.AtomicFence(m)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v73 == int32(0) {
		goto L28
	} else {
		goto L31
	}
L31:
	;
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	if v76 != 0 {
		goto L28
	} else {
		goto L32
	}
L32:
	;
	v77 = base.AtomicFence(m)
	v79 = v66 + int32(2)
	if v79 != 0 {
		v66 = v79
		goto L26
	} else {
		goto L33
	}
L33:
	;
	goto L28
L34:
	;
	goto L35
L35:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	v88 = int32(2147483647)
	if v87&v88 != v88 {
		goto L37
	} else {
		goto L38
	}
L36:
	;
	goto L24
L37:
	;
	v123 = F___pthread_rwlock_tryrdlock(m, v58)
	mBase = m.M
	if v123 == int32(10) {
		goto L35
	} else {
		goto L47
	}
L38:
	;
	goto L39
L39:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v99 = base.AtomicRmwCmpxchg32(m, v58, int32(4), v95, v95+int32(1))
	if v95 != v99 {
		goto L39
	} else {
		goto L41
	}
L40:
	;
	v101 = int32(-1)
	v103 = base.AtomicRmwCmpxchg32(m, v58, int32(0), v87, v101)
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 8, 4)))
	v106 = F___timedwait(m, v58, v101)
	mBase = m.M
	goto L42
L41:
	;
	goto L40
L42:
	;
	v110 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 4, 4)))
	v114 = base.AtomicRmwCmpxchg32(m, v58, int32(4), v110, v110-int32(1))
	if v110 != v114 {
		goto L42
	} else {
		goto L44
	}
L43:
	;
	if v106 == int32(0) {
		goto L37
	} else {
		goto L45
	}
L44:
	;
	goto L43
L45:
	;
	if v106 != int32(27) {
		goto L24
	} else {
		goto L46
	}
L46:
	;
	goto L37
L47:
	;
	goto L36
}

package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZL18delete_table_forceP3THDP13st_plugin_intPv(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v58 int64
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	v4 = int32(0)
	v6 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 1))))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+int32(36))), 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 276, 4)))
	if v6 != base.B2i32(v10 != v4) {
		v66 = v4
		return v66
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10446, 1))))
		if v14 == int32(1) {
			v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9, 1))))
			if v17&int32(64) != 0 {
				v66 = v4
				return v66
			} else {
				v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
				v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				v24 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, v9, v20, v21, v22, int32(0))
				mBase = m.M
				v27 = m.ExcPending
				if v27 != 0 {
					return int32(0)
				} else {
					if int32(0) < v24 {
						if v24 <= int32(1145) {
							switch v24 - int32(29) {
							case 0, 15:
								v66 = v4
							case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
								v62 = v24
								v63 = v4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
								v66 = v63
							default:
								switch v24 - int32(138) {
								case 0, 17:
									v66 = v4
								case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
									v62 = v24
									v63 = v4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
									v66 = v63
								default:
									if v24 != int32(6) {
										v62 = v24
										v63 = v4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
										v66 = v63
									} else {
										v38 = m.G1
										v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
										v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
										if v42 != int32(44) {
											v62 = v24
											v63 = v4
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
											v66 = v63
										} else {
											v66 = v4
										}
									}
								}
							}
						} else {
							if v24 == int32(1146) {
								v66 = v4
							} else {
								if v24 == int32(1347) {
									v66 = v4
								} else {
									if v24 != int32(1932) {
										v62 = v24
										v63 = v4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
										v66 = v63
									} else {
										v66 = v4
									}
								}
							}
						}
					} else {
						if v24 != 0 {
							v66 = v4
						} else {
							v51 = int32(1)
							v52 = int32(0)
							v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9, 1))))
							if v53&int32(128) == v52 {
								v62 = v52
								v63 = v51
							} else {
								v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7472, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7472, 8))) = v58 | int64(268435456)
								v62 = v52
								v63 = v51
							}
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
							v66 = v63
						}
					}
					return v66
				}
			}
		} else {
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
			v24 = F__Z15ha_delete_tableP3THDP10handlertonPKcPK25st_mysql_const_lex_stringS7_b(m, l0, v9, v20, v21, v22, int32(0))
			mBase = m.M
			v27 = m.ExcPending
			if v27 != 0 {
				return int32(0)
			} else {
				if int32(0) < v24 {
					if v24 <= int32(1145) {
						switch v24 - int32(29) {
						case 0, 15:
							v66 = v4
						case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
							v62 = v24
							v63 = v4
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
							v66 = v63
						default:
							switch v24 - int32(138) {
							case 0, 17:
								v66 = v4
							case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16:
								v62 = v24
								v63 = v4
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
								v66 = v63
							default:
								if v24 != int32(6) {
									v62 = v24
									v63 = v4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
									v66 = v63
								} else {
									v38 = m.G1
									v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38+int32(368))), 0, 4)))
									v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4)))
									if v42 != int32(44) {
										v62 = v24
										v63 = v4
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
										v66 = v63
									} else {
										v66 = v4
									}
								}
							}
						}
					} else {
						if v24 == int32(1146) {
							v66 = v4
						} else {
							if v24 == int32(1347) {
								v66 = v4
							} else {
								if v24 != int32(1932) {
									v62 = v24
									v63 = v4
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
									v66 = v63
								} else {
									v66 = v4
								}
							}
						}
					}
				} else {
					if v24 != 0 {
						v66 = v4
					} else {
						v51 = int32(1)
						v52 = int32(0)
						v53 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 9, 1))))
						if v53&int32(128) == v52 {
							v62 = v52
							v63 = v51
						} else {
							v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7472, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7472, 8))) = v58 | int64(268435456)
							v62 = v52
							v63 = v51
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4))) = v62
						v66 = v63
					}
				}
				return v66
			}
		}
	}
}
func F__ZL18fix_trans_mem_rootP7sys_varP3THD13enum_var_type(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	if l2 != int32(2) {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 9936, 4)))
		v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2296, 4)))
		v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2300, 4)))
		F_reset_root_defaults(m, v6+int32(268), v9, v10)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			return int32(0)
		} else {
			return int32(0)
		}
	} else {
		return int32(0)
	}
}
func F__ZL18innobase_savepointP3THDPv(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v28 int32
	_ = v28
	var v30 int64
	_ = v30
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v49 int64
	_ = v49
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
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
	var v80 int32
	_ = v80
	v7 = m.G0
	v8 = F__ZL16check_trx_existsP3THD(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		m.ExcPending = 0
		m.G0 = v7
		F__ZSt9terminatev(m)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		v11 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, v8, int32(112), 4)))))
		if v11 == int32(2) {
			v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1512, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1520, 8))) = v30
			v33 = int32(0)
			v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 1))))
			v35 = int32(96)
			if v34&v35 == v35 {
				v80 = v33
			} else {
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1752, 4)))
				v41 = v8 + int32(1756)
				if v39 == v41 {
					v80 = v33
				} else {
					v43 = v39
					for {
						v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8))) = v49 & int64(9223372036854775807)
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
						if v53 != 0 {
							v56 = v53
							for {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
								if v60 != 0 {
									v56 = v60
									continue
								} else {
									break
								}
								break
							}
							v70 = v56
						} else {
							v61 = v43
							for {
								v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
								v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
								if v61 != v68 {
									v61 = v67
									continue
								} else {
									break
								}
								break
							}
							v70 = v67
						}
						if v70 != v41 {
							v43 = v70
							continue
						} else {
							break
						}
						break
					}
					v80 = v33
				}
			}
			return v80
		} else {
			if v11 != 0 {
				v80 = int32(153)
				return v80
			} else {
				F__Z31trx_start_if_not_started_xa_lowP5trx_tb(m, v8, int32(0))
				mBase = m.M
				v17 = m.ExcPending
				if v17 != 0 {
					m.ExcPending = 0
					m.G0 = v7
					F__ZSt9terminatev(m)
					mBase = m.M
					v28 = m.ExcPending
					if v28 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v30 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1512, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v30
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1520, 8))) = v30
					v33 = int32(0)
					v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1432, 1))))
					v35 = int32(96)
					if v34&v35 == v35 {
						v80 = v33
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 1752, 4)))
						v41 = v8 + int32(1756)
						if v39 == v41 {
							v80 = v33
						} else {
							v43 = v39
							for {
								v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 24, 8))) = v49 & int64(9223372036854775807)
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v43)), 4, 4)))
								if v53 != 0 {
									v56 = v53
									for {
										v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
										if v60 != 0 {
											v56 = v60
											continue
										} else {
											break
										}
										break
									}
									v70 = v56
								} else {
									v61 = v43
									for {
										v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v61)), 8, 4)))
										v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 4)))
										if v61 != v68 {
											v61 = v67
											continue
										} else {
											break
										}
										break
									}
									v70 = v67
								}
								if v70 != v41 {
									v43 = v70
									continue
								} else {
									break
								}
								break
							}
							v80 = v33
						}
					}
					return v80
				}
			}
		}
	}
}
func F__ZL18prepare_for_repairP3THDP10TABLE_LISTP15st_ha_check_opt(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v35 int32
	_ = v35
	var v41 int64
	_ = v41
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v69 int32
	_ = v69
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v110 int32
	_ = v110
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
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
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v169 int32
	_ = v169
	var v172 int32
	_ = v172
	var v174 int32
	_ = v174
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v200 int32
	_ = v200
	var v201 int64
	_ = v201
	var v211 int32
	_ = v211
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
	var v219 int32
	_ = v219
	var v220 int32
	_ = v220
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v255 int32
	_ = v255
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v282 int32
	_ = v282
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v293 int32
	_ = v293
	var v294 int32
	_ = v294
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v327 int32
	_ = v327
	var v328 int64
	_ = v328
	var v331 int32
	_ = v331
	var v334 int32
	_ = v334
	var v336 int32
	_ = v336
	var v338 int32
	_ = v338
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v361 int32
	_ = v361
	var v367 int32
	_ = v367
	v4 = int32(0)
	v10, v10__h = 0x0, 0x0
	v12 = m.G0
	v14 = v12 - int32(1984)
	m.G0 = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1436, 4))) = int32(18519724)
	base.Simd_p_v128_store(m, v14, int32(1440), v10, v10__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1456, 2))) = uint16(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1816, 4))) = v4
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1888, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1808, 4))) = int32(18584248)
	base.Simd_p_v128_store(m, v14, int32(1896), v10, v10__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1812, 4))) = v14 + int32(1808)
	goto L2
L1:
	;
	v354 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1456, 1))))
	if v354 == int32(1) {
		goto L112
	} else {
		goto L113
	}
L2:
	;
	v35 = v14 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4))) = l0
	v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 8))) = v41
	goto L7
L3:
	;
	v349 = v293
	goto L1
L4:
	;
	v327 = int32(m.ExcTag)
	v328 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v14
	v331 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1456, 1))))
	if v331 == int32(1) {
		goto L103
	} else {
		goto L104
	}
L5:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 1))))
	if v69&int32(1) == int32(0) {
		v349 = v4
		goto L1
	} else {
		goto L12
	}
L7:
	;
	goto L8
L8:
	;
	v50 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 24, 4))) = v50
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 20, 4))) = int32(2082)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 16, 4))) = int32(31536000)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 380, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 384, 4)))
	if v55|v56 == v50 {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 388, 4)))
	v63 = base.B2i32(v60 != int32(0))
	goto L11
L10:
	;
	v63 = int32(1)
	goto L11
L11:
	;
	v64 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 32, 4))) = v64
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 30, 2))) = uint16(v64)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 28, 1))) = uint8(v63)
	goto L5
L12:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v74 != 0 {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v299 = int32(0)
	F__ZN18Locked_tables_list24unlink_all_closed_tablesEP3THDP13st_mysql_lockm(m, l0+int32(10564), l0, v299, v299)
	mBase = m.M
	v302 = m.ExcPending
	if v302 != 0 {
		goto L4
	} else {
		goto L91
	}
L14:
	;
	v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 712, 1))))
	if base.Ui32(int32(9)) < base.Ui32(v133) {
		goto L34
	} else {
		goto L35
	}
L15:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v105)
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L4
	} else {
		goto L33
	}
L16:
	;
	v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 4)))
	v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 552, 4)))
	if v124 == int32(0) {
		goto L14
	} else {
		goto L31
	}
L17:
	;
	v121 = v4
	v122 = v74
	goto L16
L18:
	;
	goto L19
L19:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v75&int32(1) == int32(0) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l0+int32(296))
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L4
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	F__ZN11MDL_request16init_with_sourceEN7MDL_key18enum_mdl_namespaceEPKcS3_13enum_mdl_type17enum_mdl_durationS3_j(m, l1+int32(756), int32(2), v87, v88, int32(9), int32(1), int32(8703670), int32(148))
	mBase = m.M
	v94 = m.ExcPending
	if v94 != 0 {
		goto L4
	} else {
		goto L24
	}
L23:
	;
	goto L22
L24:
	;
	v95 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2128, 4)))
	v101 = F__Z16lock_table_namesP3THDRK14DDL_options_stP10TABLE_LISTS5_mj(m, l0, v95+int32(3528), l1, v98, v99, int32(0))
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L4
	} else {
		goto L25
	}
L25:
	;
	if v101 != 0 {
		v349 = v4
		goto L1
	} else {
		goto L26
	}
L26:
	;
	v105 = F__Z17tdc_acquire_shareP3THDP10TABLE_LISTjPP5TABLE(m, l0, l1, int32(1), int32(0))
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L4
	} else {
		goto L27
	}
L27:
	;
	if v105 == int32(0) {
		v349 = v4
		goto L1
	} else {
		goto L28
	}
L28:
	;
	v110 = int32(0)
	v117 = F__Z21open_table_from_shareP3THDP11TABLE_SHAREPK25st_mysql_const_lex_stringjjjP5TABLEbP4ListI6StringE(m, l0, v105, int32(16784352), v110, v110, v110, v14+int32(1272), v110, v110)
	mBase = m.M
	v118 = m.ExcPending
	if v118 != 0 {
		goto L4
	} else {
		goto L29
	}
L29:
	;
	if v117 != 0 {
		goto L15
	} else {
		goto L30
	}
L30:
	;
	v121 = v105
	v122 = v14 + int32(1272)
	goto L16
L31:
	;
	v129 = F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m, l0, l1, int32(16823048), int32(8639872))
	mBase = m.M
	v130 = m.ExcPending
	if v130 != 0 {
		goto L4
	} else {
		goto L32
	}
L32:
	;
	v293 = v129
	v294 = v121
	goto L13
L33:
	;
	v349 = v4
	goto L1
L34:
	;
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 4, 4)))
	v144 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 112, 4)))
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v144)), 100, 4)))
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 0, 4)))
	if v146 == int32(0) {
		v293 = v4
		v294 = v121
		goto L13
	} else {
		goto L38
	}
L35:
	;
	v136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 612, 4)))
	if v136 == int32(0) {
		goto L34
	} else {
		goto L36
	}
L36:
	;
	v141 = F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m, l0, l1, int32(16823048), int32(8441473))
	mBase = m.M
	v142 = m.ExcPending
	if v142 != 0 {
		goto L4
	} else {
		goto L37
	}
L37:
	;
	v293 = v141
	v294 = v121
	goto L13
L38:
	;
	v149 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v145)), 4, 4)))
	if v149 == int32(0) {
		v293 = v4
		v294 = v121
		goto L13
	} else {
		goto L39
	}
L39:
	;
	v152 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v123)), 368, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 20, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4))) = v149
	v157 = v14 + int32(752)
	v158 = int32(16)
	v162 = m.G0
	v164 = v162 - v158
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4))) = v14 + v158
	if v152 != 0 {
		goto L41
	} else {
		goto L42
	}
L40:
	;
	v194 = F_my_stat(m, v14+int32(752), v14-int32(-64), int32(0))
	mBase = m.M
	v195 = m.ExcPending
	if v195 != 0 {
		goto L4
	} else {
		goto L50
	}
L41:
	;
	v166 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4)))
	v167 = v157
	v168 = v152
	v169 = v166
	goto L44
L42:
	;
	v182 = v157
	goto L43
L43:
	;
	v187 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 0, 1))) = uint8(v187)
	goto L40
L44:
	;
	v172 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v168)), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 0, 1))) = uint8(v172)
	if v172 != 0 {
		goto L46
	} else {
		goto L47
	}
L45:
	;
	v182 = v167
	goto L43
L46:
	;
	v174 = int32(1)
	v167 = v167 + v174
	v168 = v168 + v174
	goto L44
L47:
	;
	goto L48
L48:
	;
	v179 = v169 + int32(4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 12, 4))) = v179
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169)), 0, 4)))
	if v181 != 0 {
		v168 = v181
		v169 = v179
		goto L44
	} else {
		goto L49
	}
L49:
	;
	goto L45
L50:
	;
	if v194 == int32(0) {
		goto L51
	} else {
		goto L52
	}
L51:
	;
	v293 = int32(0)
	v294 = v121
	goto L13
L52:
	;
	goto L53
L53:
	;
	v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27396192, 0, 4)))
	v201 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10312, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 8, 8))) = v201
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 4))) = v200
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 4))) = v14 + int32(752)
	v211 = F_my_snprintf(m, v14+int32(208), int32(544), int32(8418983), v14)
	mBase = m.M
	v212 = m.ExcPending
	if v212 != 0 {
		goto L4
	} else {
		goto L54
	}
L54:
	;
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	if v213 != 0 {
		goto L56
	} else {
		goto L57
	}
L55:
	;
	v242 = F_my_rename(m, v14+int32(752), v14+int32(208), int32(16))
	mBase = m.M
	v243 = m.ExcPending
	if v243 != 0 {
		goto L4
	} else {
		goto L66
	}
L56:
	;
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 148, 4)))
	v216 = F__Z24wait_while_table_is_usedP3THDP5TABLE17ha_extra_function(m, l0, v122, int32(48))
	mBase = m.M
	v217 = m.ExcPending
	if v217 != 0 {
		goto L4
	} else {
		goto L59
	}
L57:
	;
	goto L58
L58:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v121)
	mBase = m.M
	v228 = m.ExcPending
	if v228 != 0 {
		goto L4
	} else {
		goto L64
	}
L59:
	;
	if v216 != 0 {
		goto L60
	} else {
		goto L61
	}
L60:
	;
	v293 = int32(0)
	v294 = v121
	goto L13
L61:
	;
	goto L62
L62:
	;
	v219 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4)))
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v219)), 0, 4)))
	F__Z25close_all_tables_for_nameP3THDP11TABLE_SHARE17ha_extra_functionP5TABLE(m, l0, v220, int32(2), int32(0))
	mBase = m.M
	v224 = m.ExcPending
	if v224 != 0 {
		goto L4
	} else {
		goto L63
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = int32(0)
	v235 = v121
	v236 = v214
	goto L55
L64:
	;
	v230 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v121)), 232, 4)))
	F__ZN11TDC_element5flushEP3THDb(m, v230, l0, int32(1))
	mBase = m.M
	v233 = m.ExcPending
	if v233 != 0 {
		goto L4
	} else {
		goto L65
	}
L65:
	;
	v235 = int32(0)
	v236 = int32(0)
	goto L55
L66:
	;
	if v242 != 0 {
		goto L67
	} else {
		goto L68
	}
L67:
	;
	v246 = F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m, l0, l1, int32(16823048), int32(8641540))
	mBase = m.M
	v247 = m.ExcPending
	if v247 != 0 {
		goto L4
	} else {
		goto L70
	}
L68:
	;
	goto L69
L69:
	;
	v248 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v250 = F__Z17dd_recreate_tableP3THDPKcS2_(m, l0, v248, v249)
	mBase = m.M
	v251 = m.ExcPending
	if v251 != 0 {
		goto L4
	} else {
		goto L71
	}
L70:
	;
	v293 = v246
	v294 = v235
	goto L13
L71:
	;
	if v250 != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v255 = F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m, l0, l1, int32(16823048), int32(8639917))
	mBase = m.M
	v256 = m.ExcPending
	if v256 != 0 {
		goto L4
	} else {
		goto L75
	}
L73:
	;
	v259 = int32(1)
	goto L74
L74:
	;
	F__ZN11Query_cache10invalidateEP3THDP10TABLE_LISTc(m, l0, l1, int32(0))
	mBase = m.M
	v262 = m.ExcPending
	if v262 != 0 {
		goto L4
	} else {
		goto L76
	}
L75:
	;
	v259 = base.B2i32(v255 == int32(0))
	goto L74
L76:
	;
	v268 = F_my_rename(m, v14+int32(208), v14+int32(752), int32(16))
	mBase = m.M
	v269 = m.ExcPending
	if v269 != 0 {
		goto L4
	} else {
		goto L77
	}
L77:
	;
	if v268 != 0 {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v272 = F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m, l0, l1, int32(16823048), int32(8641675))
	mBase = m.M
	v273 = m.ExcPending
	if v273 != 0 {
		goto L4
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v274 = int32(0)
	if v259 == v274 {
		v293 = v274
		v294 = v235
		goto L13
	} else {
		goto L82
	}
L81:
	;
	v293 = v272
	v294 = v235
	goto L13
L82:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10600, 4)))
	if v277 != 0 {
		goto L83
	} else {
		goto L84
	}
L83:
	;
	v281 = F__ZN18Locked_tables_list13reopen_tablesEP3THDb(m, l0+int32(10564), l0, int32(0))
	mBase = m.M
	v282 = m.ExcPending
	if v282 != 0 {
		goto L4
	} else {
		goto L86
	}
L84:
	;
	goto L85
L85:
	;
	v285 = F__Z10open_tableP3THDP10TABLE_LISTP18Open_table_context(m, l0, l1, v35)
	mBase = m.M
	v286 = m.ExcPending
	if v286 != 0 {
		goto L4
	} else {
		goto L88
	}
L86:
	;
	if v281 != 0 {
		v293 = v274
		v294 = v235
		goto L13
	} else {
		goto L87
	}
L87:
	;
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 148, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 148, 4))) = v283
	v293 = v274
	v294 = v235
	goto L13
L88:
	;
	if v285 == int32(0) {
		v293 = v274
		v294 = v235
		goto L13
	} else {
		goto L89
	}
L89:
	;
	v291 = F__ZL17send_check_errmsgP3THDP10TABLE_LISTPK25st_mysql_const_lex_stringPKc(m, l0, l1, int32(16823048), int32(8646403))
	mBase = m.M
	v292 = m.ExcPending
	if v292 != 0 {
		goto L4
	} else {
		goto L90
	}
L90:
	;
	v293 = v291
	v294 = v235
	goto L13
L91:
	;
	if v122 != v14+int32(1272) {
		goto L92
	} else {
		goto L93
	}
L92:
	;
	if v293 == int32(0) {
		goto L97
	} else {
		goto L98
	}
L93:
	;
	F__Z8closefrmP5TABLE(m, v122)
	mBase = m.M
	v307 = m.ExcPending
	if v307 != 0 {
		goto L4
	} else {
		goto L94
	}
L94:
	;
	if v294 == int32(0) {
		goto L92
	} else {
		goto L95
	}
L95:
	;
	F__Z17tdc_release_shareP11TABLE_SHARE(m, v294)
	mBase = m.M
	v311 = m.ExcPending
	if v311 != 0 {
		goto L4
	} else {
		goto L96
	}
L96:
	;
	goto L92
L97:
	;
	v349 = int32(0)
	goto L1
L98:
	;
	goto L99
L99:
	;
	if v74 != 0 {
		v349 = v293
		goto L1
	} else {
		goto L100
	}
L100:
	;
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 10340, 4)))
	if v315&int32(1) != 0 {
		v349 = v293
		goto L1
	} else {
		goto L101
	}
L101:
	;
	F__ZN11MDL_context27release_transactional_locksEP3THD(m, l0+int32(296))
	mBase = m.M
	v321 = m.ExcPending
	if v321 != 0 {
		goto L4
	} else {
		goto L102
	}
L102:
	;
	goto L3
L103:
	;
	v334 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1456, 1))) = uint8(v334)
	goto L106
L104:
	;
	goto L105
L105:
	;
	{
		m.ExcTag = uint32(v327)
		m.ExcVals[0] = uint64(v328)
		m.ExcPending = 1
	}
	goto L110
L106:
	;
	v336 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1440, 4)))
	F_my_free(m, v336)
	mBase = m.M
	v338 = m.ExcPending
	if v338 != 0 {
		goto L108
	} else {
		goto L109
	}
L107:
	;
	goto L105
L108:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v346 = m.ExcPending
	if v346 != 0 {
		goto L110
	} else {
		goto L111
	}
L109:
	;
	goto L107
L110:
	;
	return int32(0)
L111:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L112:
	;
	v357 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1456, 1))) = uint8(v357)
	goto L115
L113:
	;
	goto L114
L114:
	;
	m.G0 = v14 + int32(1984)
	return v349
L115:
	;
	v359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 1440, 4)))
	F_my_free(m, v359)
	mBase = m.M
	v361 = m.ExcPending
	if v361 != 0 {
		goto L117
	} else {
		goto L118
	}
L116:
	;
	goto L114
L117:
	;
	m.ExcPending = 0
	m.G0 = v14
	F__ZSt9terminatev(m)
	mBase = m.M
	v367 = m.ExcPending
	if v367 != 0 {
		goto L110
	} else {
		goto L119
	}
L118:
	;
	goto L116
L119:
	;
	base.Wasm_trap_unreachable()
	for {
	}
}
func F__ZL18read_ddl_log_entryjP16st_ddl_log_entry(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v35 int32
	_ = v35
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v45 int64
	_ = v45
	var v48, v48__h uint64
	_, _ = v48, v48__h
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v89 int32
	_ = v89
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v138 int32
	_ = v138
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v165 int32
	_ = v165
	var v166 int32
	_ = v166
	var v169 int32
	_ = v169
	var v176 int32
	_ = v176
	var v177 int32
	_ = v177
	var v178 int32
	_ = v178
	var v185 int32
	_ = v185
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498784, 0, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
	v22 = F_my_pread(m, v14, v16, v18, base.I64_extend_i32_u(l0*v18), int32(20))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = l0
			F__Z15sql_print_errorPKcz(m, int32(8429427), v11)
			mBase = m.M
			v29 = m.ExcPending
			if v29 != 0 {
				return int32(0)
			} else {
				m.G0 = v11 + int32(16)
				return base.B2i32(v22 != int32(0))
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 100, 4))) = l0
			v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498772, 0, 4)))
			v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4))) = v33
			v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 1, 1))))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4))) = v35
			v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 2, 1))))
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 116, 1))) = uint8(v37)
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 4, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 96, 4))) = v39
			v41 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 8, 2))))
			*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 2))) = uint16(v41)
			v43 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 10, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 80, 8))) = v43
			v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 34, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 88, 8))) = v45
			base.Simd_p_fx170(m, v32, l1)
			v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498796, 0, 4)))
			v53 = v32 + v52
			v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27498792, 0, 4)))
			if base.Ui32(v52) < base.Ui32(v55+int32(3)) {
				v76 = int32(8951523)
				v77 = int32(0)
				v78 = v53
			} else {
				v59 = v32 + v55
				v60 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v59)), 0, 2))))
				v62 = v60 + int32(1)
				if base.Ui32(v52) < base.Ui32(v55+v62+int32(2)) {
					v76 = int32(8951523)
					v77 = int32(0)
					v78 = v53
				} else {
					v68 = v59 + int32(2)
					v76 = v68
					v77 = v60
					v78 = v62 + v68
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4))) = v77
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v76
			if base.Ui32(v78+int32(3)) <= base.Ui32(v53) {
				v85 = v78 + int32(2)
				v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 0, 2))))
				v89 = v85 + v86 + int32(1)
				if base.Ui32(v89) <= base.Ui32(v53) {
					v96 = v89
					v97 = v85
					v98 = v86
				} else {
					v96 = v53
					v97 = int32(8951523)
					v98 = int32(0)
				}
			} else {
				v96 = v53
				v97 = int32(8951523)
				v98 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4))) = v98
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v97
			if base.Ui32(v96+int32(3)) <= base.Ui32(v53) {
				v105 = v96 + int32(2)
				v106 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 2))))
				v109 = v105 + v106 + int32(1)
				if base.Ui32(v109) <= base.Ui32(v53) {
					v116 = v109
					v117 = v105
					v118 = v106
				} else {
					v116 = v53
					v117 = int32(8951523)
					v118 = int32(0)
				}
			} else {
				v116 = v53
				v117 = int32(8951523)
				v118 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v118
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v117
			if base.Ui32(v116+int32(3)) <= base.Ui32(v53) {
				v125 = v116 + int32(2)
				v126 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 0, 2))))
				v129 = v125 + v126 + int32(1)
				if base.Ui32(v129) <= base.Ui32(v53) {
					v136 = v129
					v137 = v125
					v138 = v126
				} else {
					v136 = v53
					v137 = int32(8951523)
					v138 = int32(0)
				}
			} else {
				v136 = v53
				v137 = int32(8951523)
				v138 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4))) = v138
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4))) = v137
			if base.Ui32(v136+int32(3)) <= base.Ui32(v53) {
				v145 = v136 + int32(2)
				v146 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 0, 2))))
				v149 = v145 + v146 + int32(1)
				if base.Ui32(v149) <= base.Ui32(v53) {
					v156 = v149
					v157 = v145
					v158 = v146
				} else {
					v156 = v53
					v157 = int32(8951523)
					v158 = int32(0)
				}
			} else {
				v156 = v53
				v157 = int32(8951523)
				v158 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v158
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v157
			if base.Ui32(v156+int32(3)) <= base.Ui32(v53) {
				v165 = v156 + int32(2)
				v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v156)), 0, 2))))
				v169 = v165 + v166 + int32(1)
				if base.Ui32(v169) <= base.Ui32(v53) {
					v176 = v169
					v177 = v165
					v178 = v166
				} else {
					v176 = v53
					v177 = int32(8951523)
					v178 = int32(0)
				}
			} else {
				v176 = v53
				v177 = int32(8951523)
				v178 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v178
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))) = v177
			if base.Ui32(v176+int32(3)) <= base.Ui32(v53) {
				v185 = v176 + int32(2)
				v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 0, 2))))
				v189 = v185 + v186 + int32(1)
				if base.Ui32(v189) <= base.Ui32(v53) {
					v196 = v189
					v197 = v185
					v198 = v186
				} else {
					v196 = v53
					v197 = int32(8951523)
					v198 = int32(0)
				}
			} else {
				v196 = v53
				v197 = int32(8951523)
				v198 = int32(0)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 52, 4))) = v198
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4))) = v197
			if base.Ui32(v196+int32(3)) <= base.Ui32(v53) {
				v205 = v196 + int32(2)
				v206 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v196)), 0, 2))))
				if base.Ui32(v205+v206+int32(1)) <= base.Ui32(v53) {
					v215 = v206
					v216 = v205
				} else {
					v215 = int32(0)
					v216 = int32(8951523)
				}
			} else {
				v215 = int32(0)
				v216 = int32(8951523)
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4))) = v215
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4))) = v216
			m.G0 = v11 + int32(16)
			return base.B2i32(v22 != int32(0))
		}
	}
}
func F__ZL18read_warning_countP3THD(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16248, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 688, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 56, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 48, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 52, 4)))
	return base.I64_extend_i32_u(v4 + v5 + v7)
}
func F__ZL18row_import_cleanupP14row_prebuilt_t7dberr_tP12dict_table_t(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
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
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v99 int32
	_ = v99
	var v103 int64
	_ = v103
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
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
	var v139 int64
	_ = v139
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v148 int32
	_ = v148
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v167 int32
	_ = v167
	var v174 int32
	_ = v174
	var v176 int32
	_ = v176
	var v180 int32
	_ = v180
	var v185 int32
	_ = v185
	var v187 int32
	_ = v187
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v210 int32
	_ = v210
	var v211 int32
	_ = v211
	var v212 int32
	_ = v212
	var v216 int32
	_ = v216
	var v219 int32
	_ = v219
	var v223 int32
	_ = v223
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	var v241 int32
	_ = v241
	var v244 int32
	_ = v244
	var v245 int32
	_ = v245
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v262 int32
	_ = v262
	var v266 int32
	_ = v266
	var v269 int32
	_ = v269
	var v273 int32
	_ = v273
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v292 int32
	_ = v292
	var v301, v301__h uint64
	_, _ = v301, v301__h
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v322 int32
	_ = v322
	var v325 int32
	_ = v325
	var v329 int32
	_ = v329
	var v346 int32
	_ = v346
	var v349 int32
	_ = v349
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v365 int32
	_ = v365
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v391 int32
	_ = v391
	var v393 int32
	_ = v393
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v400 int32
	_ = v400
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v419 int32
	_ = v419
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	var v439 int32
	_ = v439
	var v442 int32
	_ = v442
	var v443 int32
	_ = v443
	var v451 int32
	_ = v451
	var v455 int32
	_ = v455
	var v460 int32
	_ = v460
	var v463 int32
	_ = v463
	var v467 int32
	_ = v467
	var v476 int32
	_ = v476
	var v477 int32
	_ = v477
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v487 int32
	_ = v487
	var v495 int32
	_ = v495
	var v499 int32
	_ = v499
	var v511 int32
	_ = v511
	var v516 int32
	_ = v516
	var v517 int32
	_ = v517
	var v523 int32
	_ = v523
	var v531 int32
	_ = v531
	var v532 int32
	_ = v532
	var v533 int32
	_ = v533
	var v545 int32
	_ = v545
	var v557 int64
	_ = v557
	var v563 int32
	_ = v563
	var v567 int32
	_ = v567
	var v568 int64
	_ = v568
	var v572 int32
	_ = v572
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	v9 = m.G0
	v11 = v9 - int32(768)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l1 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	if l2 == int32(0) {
		v241 = v13
		goto L29
	} else {
		goto L30
	}
L2:
	;
	F__ZN2ib4infoD2Ev(m, v32)
	mBase = m.M
	v64 = m.ExcPending
	if v64 != 0 {
		goto L9
	} else {
		goto L21
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v14 | int32(8388608)
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4)))
	if v18 != 0 {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L5
L5:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	F__ZN5trx_t6commitEv(m, v60)
	mBase = m.M
	v62 = m.ExcPending
	if v62 != 0 {
		goto L9
	} else {
		goto L20
	}
L6:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4)))
	F__Z20fil_close_tablespacej(m, v19)
	mBase = m.M
	v23 = m.ExcPending
	if v23 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v27 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 1500, 4))) = v27
	base.MemoryFill(m, v11, v27, int32(140))
	v32 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11)
	mBase = m.M
	v33 = m.ExcPending
	if v33 != 0 {
		goto L9
	} else {
		goto L11
	}
L9:
	;
	return int32(0)
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 28, 4))) = int32(0)
	goto L8
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 720, 4))) = int32(8923106)
	goto L12
L12:
	;
	v38 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v32, v11+int32(720))
	mBase = m.M
	v39 = m.ExcPending
	if v39 != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v53 = int32(m.ExcTag)
	v54 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN2ib4infoD2Ev(m, v32)
	mBase = m.M
	v58 = m.ExcPending
	if v58 != 0 {
		goto L9
	} else {
		goto L19
	}
L15:
	;
	v42 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v38, v13+int32(12))
	mBase = m.M
	v43 = m.ExcPending
	if v43 != 0 {
		goto L14
	} else {
		goto L16
	}
L16:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 720, 4))) = int32(8928244)
	v48 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v42, v11+int32(720))
	mBase = m.M
	v49 = m.ExcPending
	if v49 != 0 {
		goto L14
	} else {
		goto L17
	}
L17:
	;
	v50 = F__ZN2ib6loggerlsE7dberr_t(m, v48, l1)
	mBase = m.M
	v51 = m.ExcPending
	if v51 != 0 {
		goto L14
	} else {
		goto L18
	}
L18:
	;
	goto L2
L19:
	;
	{
		m.ExcTag = uint32(v53)
		m.ExcVals[0] = uint64(v54)
		m.ExcPending = 1
	}
	goto L9
L20:
	;
	goto L1
L21:
	;
	v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 92, 4)))
	if v65 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	v69 = v65
	goto L25
L23:
	;
	goto L24
L24:
	;
	v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v87 = F__ZN5trx_t8rollbackEPKy(m, v85, int32(0))
	mBase = m.M
	v88 = m.ExcPending
	if v88 != 0 {
		goto L9
	} else {
		goto L28
	}
L25:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 20, 4))) = int32(-1)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 60, 4)))
	if v76 != 0 {
		v69 = v76
		goto L25
	} else {
		goto L27
	}
L26:
	;
	goto L24
L27:
	;
	goto L26
L28:
	;
	goto L1
L29:
	;
	v244 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v245 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 1439, 1))))
	if v245 == int32(1) {
		goto L85
	} else {
		goto L86
	}
L30:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if l2 == v99 {
		v241 = v13
		goto L29
	} else {
		goto L31
	}
L31:
	;
	if l1 == int32(0) {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	v158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v159 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v158)), 1439, 1))))
	if v159 != 0 {
		goto L49
	} else {
		goto L50
	}
L33:
	;
	v153 = F__ZN2ib4warnD2Ev(m, v125)
	mBase = m.M
	v154 = m.ExcPending
	if v154 != 0 {
		goto L9
	} else {
		goto L48
	}
L34:
	;
	v103 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v99)), 0, 8)))
	v106 = base.AtomicRmwSub32(m, v99, int32(352), int32(1))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v108 = int32(0)
	F__ZN10dict_sys_t6removeEP12dict_table_tbb(m, v107, v108, v108)
	mBase = m.M
	v111 = m.ExcPending
	if v111 != 0 {
		goto L9
	} else {
		goto L37
	}
L35:
	;
	goto L36
L36:
	;
	v145 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	if v145 == int32(0) {
		v156 = v13
		goto L32
	} else {
		goto L46
	}
L37:
	;
	v113 = int32(0)
	v116 = F__Z21dict_table_open_on_idyb15dict_table_op_tP3THDPP10MDL_ticket(m, v103, int32(1), v113, v113, v113)
	mBase = m.M
	v117 = m.ExcPending
	if v117 != 0 {
		goto L9
	} else {
		goto L38
	}
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v116
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 28, 4))) = v119
	v121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	base.MemoryFill(m, v11, int32(0), int32(140))
	v125 = F__ZNSt3__219basic_ostringstreamIcNS_11char_traitsIcEENS_9allocatorIcEEEC1B8ne200100Ev(m, v11)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L9
	} else {
		goto L39
	}
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 720, 4))) = int32(8924171)
	goto L40
L40:
	;
	v131 = F__ZN2ib6loggerlsIPhEERS0_RKT_(m, v125, v11+int32(720))
	mBase = m.M
	v132 = m.ExcPending
	if v132 != 0 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v138 = int32(m.ExcTag)
	v139 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	v142 = F__ZN2ib4warnD2Ev(m, v125)
	mBase = m.M
	v143 = m.ExcPending
	if v143 != 0 {
		goto L9
	} else {
		goto L45
	}
L43:
	;
	v133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v136 = F__ZN2ib6loggerlsI12table_name_tEERS0_RKT_(m, v131, v133+int32(12))
	mBase = m.M
	v137 = m.ExcPending
	if v137 != 0 {
		goto L42
	} else {
		goto L44
	}
L44:
	;
	goto L33
L45:
	;
	{
		m.ExcTag = uint32(v138)
		m.ExcVals[0] = uint64(v139)
		m.ExcPending = 1
	}
	goto L9
L46:
	;
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	F__Z20fil_close_tablespacej(m, v148)
	mBase = m.M
	v150 = m.ExcPending
	if v150 != 0 {
		goto L9
	} else {
		goto L47
	}
L47:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4))) = int32(0)
	v156 = v13
	goto L32
L48:
	;
	v156 = v121
	goto L32
L49:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 92, 4)))
	if v176 != 0 {
		goto L60
	} else {
		goto L61
	}
L50:
	;
	goto L51
L51:
	;
	v162 = int32(0)
	v166 = base.AtomicRmwCmpxchg32(m, int32(18739648), v162, v162, int32(2147483647))
	if v166 != 0 {
		goto L55
	} else {
		goto L56
	}
L52:
	;
	if v167 == int32(0) {
		goto L49
	} else {
		goto L58
	}
L54:
	;
	goto L52
L55:
	;
	v167 = int32(10)
	goto L57
L56:
	;
	v167 = v162
	goto L57
L57:
	;
	goto L54
L58:
	;
	F__ZN10dict_sys_t9lock_waitEv(m)
	mBase = m.M
	v174 = m.ExcPending
	if v174 != 0 {
		goto L9
	} else {
		goto L59
	}
L59:
	;
	goto L49
L60:
	;
	v180 = v176
	goto L63
L61:
	;
	goto L62
L62:
	;
	F__Z19dict_mem_table_freeP12dict_table_t(m, l2)
	mBase = m.M
	v197 = m.ExcPending
	if v197 != 0 {
		goto L9
	} else {
		goto L67
	}
L63:
	;
	v185 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v180)), 60, 4)))
	F__Z28dict_index_remove_from_cacheP12dict_table_tP12dict_index_t(m, l2, v180)
	mBase = m.M
	v187 = m.ExcPending
	if v187 != 0 {
		goto L9
	} else {
		goto L65
	}
L64:
	;
	goto L62
L65:
	;
	if v185 != 0 {
		v180 = v185
		goto L63
	} else {
		goto L66
	}
L66:
	;
	goto L64
L67:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v199 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198)), 1439, 1))))
	if v199 != 0 {
		v241 = v156
		goto L29
	} else {
		goto L68
	}
L68:
	;
	goto L69
L69:
	;
	v200 = int32(18739648)
	goto L73
L70:
	;
	v241 = v156
	goto L29
L72:
	;
	goto L70
L73:
	;
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v211 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v212 = int32(1)
	v216 = v211 & int32(2147483647)
	if v216 != v212 {
		goto L75
	} else {
		goto L76
	}
L74:
	;
	if v223 != 0 {
		goto L82
	} else {
		goto L83
	}
L75:
	;
	v219 = v211 - v212
	goto L77
L76:
	;
	v219 = int32(0)
	goto L77
L77:
	;
	if v216 != int32(2147483647) {
		goto L78
	} else {
		goto L79
	}
L78:
	;
	v223 = v219
	goto L80
L79:
	;
	v223 = int32(0)
	goto L80
L80:
	;
	v225 = base.AtomicRmwCmpxchg32(m, v200, int32(0), v211, v223)
	if v225 != v211 {
		goto L73
	} else {
		goto L81
	}
L81:
	;
	goto L74
L82:
	;
	goto L72
L83:
	;
	v227 = int32(0)
	if base.B2i32(v210 == v227)&base.B2i32(v227 <= v211) != 0 {
		goto L82
	} else {
		goto L84
	}
L84:
	;
	F___wasilibc_futex_wake_wasix(m, v200, v216)
	mBase = m.M
	goto L82
L85:
	;
	v248 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244)), 1439, 1))) = uint8(v248)
	goto L88
L86:
	;
	v287 = v244
	goto L87
L87:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v287)), 1428, 4))) = int32(8951523)
	if l1 != 0 {
		v576 = l1
		goto L104
	} else {
		goto L105
	}
L88:
	;
	v250 = int32(18739648)
	goto L92
L89:
	;
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v287 = v286
	goto L87
L91:
	;
	goto L89
L92:
	;
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 4, 4)))
	v261 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18739648, 0, 4)))
	v262 = int32(1)
	v266 = v261 & int32(2147483647)
	if v266 != v262 {
		goto L94
	} else {
		goto L95
	}
L93:
	;
	if v273 != 0 {
		goto L101
	} else {
		goto L102
	}
L94:
	;
	v269 = v261 - v262
	goto L96
L95:
	;
	v269 = int32(0)
	goto L96
L96:
	;
	if v266 != int32(2147483647) {
		goto L97
	} else {
		goto L98
	}
L97:
	;
	v273 = v269
	goto L99
L98:
	;
	v273 = int32(0)
	goto L99
L99:
	;
	v275 = base.AtomicRmwCmpxchg32(m, v250, int32(0), v261, v273)
	if v275 != v261 {
		goto L92
	} else {
		goto L100
	}
L100:
	;
	goto L93
L101:
	;
	goto L91
L102:
	;
	v277 = int32(0)
	if base.B2i32(v260 == v277)&base.B2i32(v277 <= v261) != 0 {
		goto L101
	} else {
		goto L103
	}
L103:
	;
	F___wasilibc_futex_wake_wasix(m, v250, v266)
	mBase = m.M
	goto L101
L104:
	;
	m.G0 = v11 + int32(768)
	return v576
L105:
	;
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 92, 4)))
	v292 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v291)), 24, 4)))
	if v292&int32(16320) != int32(64) {
		v576 = int32(0)
		goto L104
	} else {
		goto L106
	}
L106:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 760, 4))) = int32(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 752, 8))) = int64(0)
	v301, v301__h = 0x0, 0x0
	base.Simd_p_v128_store(m, v11, int32(736), v301, v301__h)
	base.Simd_p_v128_store(m, v11, int32(720), v301, v301__h)
	goto L107
L107:
	;
	goto L110
L108:
	;
	F__ZN5mtr_tD2Ev(m, v11)
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L9
	} else {
		goto L151
	}
L109:
	;
	v567 = int32(m.ExcTag)
	v568 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v11
	F__ZN5mtr_tD2Ev(m, v11)
	mBase = m.M
	v572 = m.ExcPending
	if v572 != 0 {
		goto L9
	} else {
		goto L150
	}
L110:
	;
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v308 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 688, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 4))) = v308
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 24, 8))) = int64(68719476736)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 12, 4))) = v307
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 704, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v11 + int32(32)
	v322 = v11 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))) = v322
	v325 = v11 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = v325
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = v322
	goto L113
L111:
	;
	v329 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 688, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 160, 4))) = v329
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 2))) = uint16(v329)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v329
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 696, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v329
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 712, 4))) = v329
	v346 = v11 + int32(164)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 176, 4))) = v346
	v349 = v11 + int32(172)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 168, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 164, 4))) = v349
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 172, 4))) = v346
	v353 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 1))))
	v355 = v353 & int32(192)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 6, 1))) = uint8(v355)
	goto L114
L113:
	;
	goto L111
L114:
	;
	v360 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v241)), 92, 4)))
	v362 = F__ZN9btr_cur_t9open_leafEbP12dict_index_t14btr_latch_modeP5mtr_t(m, v11+int32(720), int32(0), v360, int32(1), v11)
	mBase = m.M
	v363 = m.ExcPending
	if v363 != 0 {
		goto L109
	} else {
		goto L116
	}
L115:
	;
	F__ZN5mtr_t6commitEv(m, v11)
	mBase = m.M
	v563 = m.ExcPending
	if v563 != 0 {
		goto L109
	} else {
		goto L149
	}
L116:
	;
	if v362 != 0 {
		goto L115
	} else {
		goto L117
	}
L117:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 724, 4)))
	v365 = int32(0)
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v374 = F__Z24page_dir_find_owner_slotPKh(m, v364)
	mBase = m.M
	if v374 <= v365 {
		v511 = v365
		goto L119
	} else {
		goto L120
	}
L118:
	;
	if v511 == int32(0) {
		goto L115
	} else {
		goto L144
	}
L119:
	;
	goto L118
L120:
	;
	v378 = int32(0) - v373
	v379 = v378 & v364
	v384 = int32(8)
	v385 = v379 + v373 - v374<<(uint(int32(1))%32) - v384
	v386 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 2))))
	v391 = v386<<(uint(v384)%32) | int32(base.Ui32(v386)>>(uint(v384)%32))
	v393 = v391 & int32(65535)
	if base.Ui32(v393) < base.Ui32(int32(99)) {
		v511 = v365
		goto L119
	} else {
		goto L121
	}
L121:
	;
	v396 = v378 & v385
	v399 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v396+int32(40))), 0, 2))))
	v400 = int32(8)
	if base.Ui32((v399<<(uint(v400)%32)|int32(base.Ui32(v399)>>(uint(v400)%32)))&int32(65535)) < base.Ui32(v393) {
		v511 = v365
		goto L119
	} else {
		goto L122
	}
L122:
	;
	v410 = v396 + v391&int32(65535)
	v411 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 42, 1))))
	if v411 < int32(0) {
		goto L127
	} else {
		goto L128
	}
L123:
	;
	v511 = v499
	goto L119
L124:
	;
	v467 = v410
	goto L139
L125:
	;
	v463 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 64, 2))))
	if v463 != 0 {
		v499 = v419
		goto L123
	} else {
		goto L138
	}
L126:
	;
	v460 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379)), 64, 2))))
	if v460 == int32(0) {
		v499 = v419
		goto L123
	} else {
		goto L137
	}
L127:
	;
	v419 = v410
	goto L130
L128:
	;
	goto L129
L129:
	;
	if v364 != v410 {
		goto L124
	} else {
		goto L136
	}
L130:
	;
	v428 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-int32(2))), 0, 2))))
	if v428 == int32(0) {
		v511 = v365
		goto L119
	} else {
		goto L132
	}
L131:
	;
	v455 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419-int32(3))), 0, 1))))
	switch v455 & int32(7) {
	case 0, 4:
		goto L126
	case 1:
		goto L125
	case 2:
		v499 = v419
		goto L123
	default:
		v511 = v365
		goto L119
	}
L132:
	;
	v431 = int32(8)
	v439 = (v373 - int32(1)) & (v419 + (v428<<(uint(v431)%32)|int32(base.Ui32(v428)>>(uint(v431)%32)))&int32(65535))
	if base.Ui32(v439) < base.Ui32(int32(99)) {
		v511 = v365
		goto L119
	} else {
		goto L133
	}
L133:
	;
	v442 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+int32(40))), 0, 2))))
	v443 = int32(8)
	if base.Ui32((v442<<(uint(v443)%32)|int32(base.Ui32(v442)>>(uint(v443)%32)))&int32(65535)) < base.Ui32(v439) {
		v511 = v365
		goto L119
	} else {
		goto L134
	}
L134:
	;
	v451 = v439 + v379
	if v364 != v451 {
		v419 = v451
		goto L130
	} else {
		goto L135
	}
L135:
	;
	goto L131
L136:
	;
	v499 = int32(0)
	goto L123
L137:
	;
	v511 = v365
	goto L119
L138:
	;
	v511 = v365
	goto L119
L139:
	;
	v476 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v467-int32(2))), 0, 2))))
	v477 = int32(8)
	v483 = (v476<<(uint(v477)%32) | int32(base.Ui32(v476)>>(uint(v477)%32))) & int32(65535)
	if base.Ui32(v483) < base.Ui32(int32(101)) {
		v511 = v365
		goto L119
	} else {
		goto L141
	}
L140:
	;
	v499 = v467
	goto L123
L141:
	;
	v486 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v379+int32(40))), 0, 2))))
	v487 = int32(8)
	if base.Ui32((v486<<(uint(v487)%32)|int32(base.Ui32(v486)>>(uint(v487)%32)))&int32(65535)) < base.Ui32(v483) {
		v511 = v365
		goto L119
	} else {
		goto L142
	}
L142:
	;
	v495 = v483 + v379
	if v364 != v495 {
		v467 = v495
		goto L139
	} else {
		goto L143
	}
L143:
	;
	goto L140
L144:
	;
	v516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27619104, 0, 4)))
	v517 = int32(1)
	v523 = (v516-v517)&v511&int32(65535) - int32(99)
	if v517<<(uint(v523)%32)&int32(139269) != 0 {
		goto L145
	} else {
		goto L146
	}
L145:
	;
	v531 = base.B2i32(base.Ui32(v523) <= base.Ui32(int32(17)))
	goto L147
L146:
	;
	v531 = int32(0)
	goto L147
L147:
	;
	if v531 != 0 {
		goto L115
	} else {
		goto L148
	}
L148:
	;
	v532 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511)), 0, 2))))
	v533 = int32(8)
	v545 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v511+int32(2))), 0, 4)))
	v557 = base.I64_extend_i32_u(v532<<(uint(v533)%32)|int32(base.Ui32(v532)>>(uint(v533)%32)))&int64(65535)<<(uint(int64(32))%64) | base.I64_extend_i32_u(int32(base.Ui32((v545^base.I32_rotr(v545, int32(16)))&int32(-16711936))>>(uint(v533)%32))^base.I32_rotr(v545, v533))
	atomic.StoreUint64((*uint64)(unsafe.Add(mBase, base.AtomicEA(m, v241, int32(312), 8))), uint64(v557))
	goto L115
L149:
	;
	goto L108
L150:
	;
	{
		m.ExcTag = uint32(v567)
		m.ExcVals[0] = uint64(v568)
		m.ExcPending = 1
	}
	goto L9
L151:
	;
	v576 = v362
	goto L104
}

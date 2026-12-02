package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZZN18Rows_event_factory3getI21Update_rows_log_eventEES_vENUlP3THDP5TABLEybE_8__invokeES3_S5_yb(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v20 int32
	_ = v20
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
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
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v74 int32
	_ = v74
	var v75 int32
	_ = v75
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v105, v105__h uint64
	_, _ = v105, v105__h
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v130 int32
	_ = v130
	var v133 int32
	_ = v133
	var v141 int64
	_ = v141
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v162 int64
	_ = v162
	var v163 int64
	_ = v163
	var v164 int64
	_ = v164
	var v170 int32
	_ = v170
	var v171 int64
	_ = v171
	var v172 int64
	_ = v172
	var v177 int32
	_ = v177
	var v178 int64
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v187 int32
	_ = v187
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	v9 = m.G0
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27470960, 0, 4)))
	v14 = F_my_malloc(m, int32(200), int32(24))
	mBase = m.M
	v15 = m.ExcPending
	if v15 != 0 {
		v187 = int32(0)
		v190 = int32(m.ExcTag)
		v191 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v9
		F_my_free(m, v187)
		mBase = m.M
		v195 = m.ExcPending
		if v195 != 0 {
			m.ExcPending = 0
			m.G0 = v9
			F__ZSt9terminatev(m)
			mBase = m.M
			v203 = m.ExcPending
			if v203 != 0 {
				return int32(0)
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			{
				m.ExcTag = uint32(v190)
				m.ExcVals[0] = uint64(v191)
				m.ExcPending = 1
			}
			return int32(0)
		}
	} else {
		v16 = m.G0
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 336, 4)))
		v19 = F__ZN14Rows_log_eventC2EP3THDP5TABLEyPK9st_bitmapb14Log_event_type(m, v14, l0, l1, l2, v17, l3, int32(24))
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			v187 = v14
			v190 = int32(m.ExcTag)
			v191 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v9
			F_my_free(m, v187)
			mBase = m.M
			v195 = m.ExcPending
			if v195 != 0 {
				m.ExcPending = 0
				m.G0 = v9
				F__ZSt9terminatev(m)
				mBase = m.M
				v203 = m.ExcPending
				if v203 != 0 {
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				{
					m.ExcTag = uint32(v190)
					m.ExcVals[0] = uint64(v191)
					m.ExcPending = 1
				}
				return int32(0)
			}
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = int32(16750884)
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 344, 4)))
			v25 = v19 + int32(104)
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 96, 4)))
			if base.Ui32(v29) < base.Ui32(int32(129)) {
				v32 = v19 + int32(144)
			} else {
				v32 = int32(0)
			}
			v33 = F_my_bitmap_init(m, v25, v32, v29)
			mBase = m.M
			v34 = m.ExcPending
			if v34 != 0 {
				v177 = int32(m.ExcTag)
				v178 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v16
				v181 = F__ZN14Rows_log_eventD2Ev(m, v19)
				mBase = m.M
				v182 = m.ExcPending
				if v182 != 0 {
					v187 = v14
				} else {
					{
						m.ExcTag = uint32(v177)
						m.ExcVals[0] = uint64(v178)
						m.ExcPending = 1
					}
					v187 = v14
				}
				v190 = int32(m.ExcTag)
				v191 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v9
				F_my_free(m, v187)
				mBase = m.M
				v195 = m.ExcPending
				if v195 != 0 {
					m.ExcPending = 0
					m.G0 = v9
					F__ZSt9terminatev(m)
					mBase = m.M
					v203 = m.ExcPending
					if v203 != 0 {
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					{
						m.ExcTag = uint32(v190)
						m.ExcVals[0] = uint64(v191)
						m.ExcPending = 1
					}
					return int32(0)
				}
			} else {
				if v23 == int32(0) {
				} else {
					if v33 != 0 {
					} else {
						v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 16, 4)))
						v51 = int32(63)
						v53 = int32(6)
						v54 = int32(base.Ui32(v50+v51) >> (uint(v53) % 32))
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 16, 4)))
						v59 = int32(base.Ui32(v55+v51) >> (uint(v53) % 32))
						v61 = v59 - int32(1)
						if base.Ui32(v54) < base.Ui32(v61) {
							v63 = v54
						} else {
							v63 = v61
						}
						if v63 == int32(0) {
							v150 = v48
							v153 = v49
						} else {
							v70 = v48 + v63<<(uint(int32(3))%32)
							v72 = v48 + int32(8)
							if base.Ui32(v72) < base.Ui32(v70) {
								v74 = v70
							} else {
								v74 = v72
							}
							v75 = v48 ^ int32(-1) + v74
							if base.Ui32(v75) < base.Ui32(int32(40)) {
								v117 = v48
								v120 = v49
								v130 = v117
								v133 = v120
								for {
									v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v141
									v143 = int32(8)
									v144 = v133 + v143
									v146 = v130 + v143
									if base.Ui32(v146) < base.Ui32(v70) {
										v130 = v146
										v133 = v144
										continue
									} else {
										break
									}
									break
								}
								v150 = v146
								v153 = v144
							} else {
								if base.Ui32(int32(-16)) < base.Ui32(v49-v48) {
									v117 = v48
									v120 = v49
									v130 = v117
									v133 = v120
									for {
										v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
										*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v141
										v143 = int32(8)
										v144 = v133 + v143
										v146 = v130 + v143
										if base.Ui32(v146) < base.Ui32(v70) {
											v130 = v146
											v133 = v144
											continue
										} else {
											break
										}
										break
									}
									v150 = v146
									v153 = v144
								} else {
									v81 = int32(3)
									v84 = int32(base.Ui32(v75)>>(uint(v81)%32)) + int32(1)
									v86 = v84 & int32(1073741822)
									v88 = v86 << (uint(v81) % 32)
									v89 = v49 + v88
									v90 = v88 + v48
									v94 = v48
									v95 = v49
									v100 = v86
									for {
										v104 = int32(0)
										base.Simd_p_fx0(m, v95, v94)
										v108 = int32(16)
										v113 = v100 - int32(2)
										if v113 != 0 {
											v94 = v94 + v108
											v95 = v95 + v108
											v100 = v113
											continue
										} else {
											break
										}
										break
									}
									if v86 == v84 {
										v150 = v90
										v153 = v89
									} else {
										v117 = v90
										v120 = v89
										v130 = v117
										v133 = v120
										for {
											v141 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v133)), 0, 8)))
											*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 8))) = v141
											v143 = int32(8)
											v144 = v133 + v143
											v146 = v130 + v143
											if base.Ui32(v146) < base.Ui32(v70) {
												v130 = v146
												v133 = v144
												continue
											} else {
												break
											}
											break
										}
										v150 = v146
										v153 = v144
									}
								}
							}
						}
						if base.Ui32(v59) <= base.Ui32(v54) {
							v162 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 8, 8)))
							v163 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 8)))
							v164 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v150)), 0, 8))) = v162&(v163^v164) ^ v163
						} else {
						}
						v170 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
						v171 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8)))
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 8, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v171 & (v172 ^ int64(-1))
					}
				}
				return v19
			}
		}
	}
}
func F__ZZN3fmt3v126detail5writeIcNS0_14basic_appenderIcEETnNSt3__29enable_ifIXsr3std7is_sameIT_cEE5valueEiE4typeELi0EEET0_SA_NS0_17basic_string_viewIS7_EERKNS0_12format_specsEENKUljNSB_IcEEE_clEjSG_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h uint64
	_, _, _, _, _, _, _, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h, __sv4, __sv4__h, __sv5, __sv5__h, __sv6, __sv6__h
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v36 int32
	_ = v36
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v76 int32
	_ = v76
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
	var v90 int32
	_ = v90
	var v95 int32
	_ = v95
	var v97 int32
	_ = v97
	var v100 int32
	_ = v100
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v113 int32
	_ = v113
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v128 int32
	_ = v128
	var v129 int32
	_ = v129
	var v136 int32
	_ = v136
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v143 int32
	_ = v143
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v165 int32
	_ = v165
	var v178 int32
	_ = v178
	var v179 int32
	_ = v179
	var v182 int32
	_ = v182
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v189 int32
	_ = v189
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v199 int32
	_ = v199
	var v202 int32
	_ = v202
	var v203 int32
	_ = v203
	var v205 int32
	_ = v205
	var v225 int32
	_ = v225
	var v240 int32
	_ = v240
	var v258 int32
	_ = v258
	var v260 int32
	_ = v260
	var v261 int32
	_ = v261
	var v265 int32
	_ = v265
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v270 int32
	_ = v270
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v273 int32
	_ = v273
	var v274 int32
	_ = v274
	var v275 int32
	_ = v275
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v283 int32
	_ = v283
	var v284 int32
	_ = v284
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v290 int32
	_ = v290
	var v293 int32
	_ = v293
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v302 int32
	_ = v302
	var v303 int32
	_ = v303
	var v307 int32
	_ = v307
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v317 int32
	_ = v317
	var v329, v329__h uint64
	_, _ = v329, v329__h
	var v366 int32
	_ = v366
	var v367 int32
	_ = v367
	var v370 int32
	_ = v370
	var v371 int32
	_ = v371
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v377 int32
	_ = v377
	var v378 int32
	_ = v378
	var v379 int32
	_ = v379
	var v382 int32
	_ = v382
	var v383 int32
	_ = v383
	var v384 int32
	_ = v384
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v389 int32
	_ = v389
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v395 int32
	_ = v395
	var v396 int32
	_ = v396
	var v399 int32
	_ = v399
	var v402 int32
	_ = v402
	var v403 int32
	_ = v403
	var v408 int32
	_ = v408
	v10 = m.G0
	v12 = v10 - int32(288)
	m.G0 = v12
	v14 = int32(1)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	if v16 != v14 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(288)
	return v408
L2:
	;
	if base.Ui32(l1) < base.Ui32(int32(4352)) {
		v367 = v14
		goto L68
	} else {
		goto L69
	}
L3:
	;
	if base.Ui32(l1) < base.Ui32(int32(32)) {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 24, 4))) = int32(7455)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 8))) = int64(1099511627776)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4))) = v12 + int32(28)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4))) = l1
	v258 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4))) = v258
	v260 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v261 = v258 + v260
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 4, 4))) = v261
	v265 = F__ZN3fmt3v126detail16write_escaped_cpINS0_14basic_appenderIcEEcEET_S5_RKNS1_18find_escape_resultIT0_EE(m, v12+int32(12), v12)
	mBase = m.M
	v268 = m.ExcPending
	if v268 != 0 {
		goto L60
	} else {
		goto L61
	}
L5:
	;
	if l1 == int32(34) {
		goto L4
	} else {
		goto L6
	}
L6:
	;
	if l1 == int32(92) {
		goto L4
	} else {
		goto L7
	}
L7:
	;
	if l1 == int32(127) {
		goto L4
	} else {
		goto L8
	}
L8:
	;
	v27 = int32(0)
	if base.Ui32(l1) <= base.Ui32(int32(65535)) {
		goto L11
	} else {
		goto L12
	}
L9:
	;
	if v240&int32(1) != 0 {
		goto L2
	} else {
		goto L59
	}
L10:
	;
	goto L9
L11:
	;
	v36 = int32(base.Ui32(l1) >> (uint(int32(8)) % 32))
	v40 = v27
	v43 = v27
	goto L14
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(l1) <= base.Ui32(int32(131071)) {
		goto L35
	} else {
		goto L36
	}
L14:
	;
	v47 = v43 << (uint(int32(1)) % 32)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16597472, 1))))
	if base.Ui32(v48) <= base.Ui32(v36) {
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v88 = l1
	v89 = int32(1)
	v90 = int32(0)
	goto L28
L16:
	;
	v50 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 16597473, 1))))
	v51 = v40 + v50
	if v36 != v48 {
		goto L19
	} else {
		goto L20
	}
L17:
	;
	goto L18
L18:
	;
	goto L15
L19:
	;
	v76 = v43 + int32(1)
	if v76 != int32(41) {
		v40 = v51
		v43 = v76
		goto L14
	} else {
		goto L27
	}
L20:
	;
	v54 = v40
	goto L21
L21:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v54+int32(16597568))), 0, 1))))
	if l1&int32(255) != v62 {
		goto L23
	} else {
		goto L24
	}
L22:
	;
	v240 = int32(0)
	goto L10
L23:
	;
	v65 = v54 + int32(1)
	if base.Ui32(v65) < base.Ui32(v51) {
		v54 = v65
		goto L21
	} else {
		goto L26
	}
L24:
	;
	goto L25
L25:
	;
	goto L22
L26:
	;
	goto L19
L27:
	;
	goto L18
L28:
	;
	v95 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16598128, 1))))
	v97 = v95 & int32(255)
	if int32(0) <= v95 {
		goto L30
	} else {
		goto L31
	}
L29:
	;
	v240 = v114
	goto L10
L30:
	;
	v108 = v97
	v109 = v90
	goto L32
L31:
	;
	v100 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 16598129, 1))))
	v108 = v100 | v97<<(uint(int32(8))%32)&int32(32512)
	v109 = v90 + int32(1)
	goto L32
L32:
	;
	v110 = v88 - v108
	if v110 < int32(0) {
		v240 = v89
		goto L10
	} else {
		goto L33
	}
L33:
	;
	v113 = int32(1)
	v114 = v89 ^ v113
	v116 = v109 + v113
	if base.Ui32(v116) < base.Ui32(int32(309)) {
		v88 = v110
		v89 = v114
		v90 = v116
		goto L28
	} else {
		goto L34
	}
L34:
	;
	goto L29
L35:
	;
	v122 = l1 & int32(65535)
	v124 = int32(base.Ui32(v122) >> (uint(int32(8)) % 32))
	v128 = int32(0)
	v129 = v27
	goto L38
L36:
	;
	goto L37
L37:
	;
	v225 = int32(1114112)
	__sv1, __sv1__h = base.Simd_p_fx123(m, l1, 0xfffd48cbfffd5922, 0xfffd141ffffd315e, 0xb00000022, 0xc1f0000000e)
	v240 = (base.Simd_p_v128_any_true(__sv1, __sv1__h) ^ int32(-1)) & base.B2i32(base.Ui32(l1-int32(196608)) < base.Ui32(int32(-1506))) & (base.B2i32(base.Ui32(l1-int32(917760)) < base.Ui32(int32(-716213))) & base.B2i32(base.Ui32(l1-v225) < base.Ui32(int32(-196112)))) & base.B2i32(l1&int32(-2) != int32(178206)) & base.B2i32(base.Ui32(l1) < base.Ui32(v225))
	goto L10
L38:
	;
	v136 = v128 << (uint(int32(1)) % 32)
	v137 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16597872, 1))))
	if base.Ui32(v137) <= base.Ui32(v124) {
		goto L40
	} else {
		goto L41
	}
L39:
	;
	v178 = int32(1)
	v179 = int32(0)
	v182 = v122
	goto L52
L40:
	;
	v139 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v136)), 16597873, 1))))
	v140 = v129 + v139
	if v124 != v137 {
		goto L43
	} else {
		goto L44
	}
L41:
	;
	goto L42
L42:
	;
	goto L39
L43:
	;
	v165 = v128 + int32(1)
	if v165 != int32(38) {
		v128 = v165
		v129 = v140
		goto L38
	} else {
		goto L51
	}
L44:
	;
	v143 = v129
	goto L45
L45:
	;
	v151 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143+int32(16597952))), 0, 1))))
	if l1&int32(255) != v151 {
		goto L47
	} else {
		goto L48
	}
L46:
	;
	v240 = int32(0)
	goto L10
L47:
	;
	v154 = v143 + int32(1)
	if base.Ui32(v154) < base.Ui32(v140) {
		v143 = v154
		goto L45
	} else {
		goto L50
	}
L48:
	;
	goto L49
L49:
	;
	goto L46
L50:
	;
	goto L43
L51:
	;
	goto L42
L52:
	;
	v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16598448, 1))))
	v186 = v184 & int32(255)
	if int32(0) <= v184 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v240 = v203
	goto L10
L54:
	;
	v197 = v186
	v198 = v179
	goto L56
L55:
	;
	v189 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v179)), 16598449, 1))))
	v197 = v189 | v186<<(uint(int32(8))%32)&int32(32512)
	v198 = v179 + int32(1)
	goto L56
L56:
	;
	v199 = v182 - v197
	if v199 < int32(0) {
		v240 = v178
		goto L10
	} else {
		goto L57
	}
L57:
	;
	v202 = int32(1)
	v203 = v178 ^ v202
	v205 = v198 + v202
	if base.Ui32(v205) < base.Ui32(int32(419)) {
		v178 = v203
		v179 = v205
		v182 = v199
		goto L52
	} else {
		goto L58
	}
L58:
	;
	goto L53
L59:
	;
	goto L4
L60:
	;
	return int32(0)
L61:
	;
	v269 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v270 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4)))
	v271 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 16, 4)))
	v272 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 284, 4)))
	v273 = v271 + v272
	v274 = v270 + v273
	v275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v276 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v275)), 0, 4)))
	if base.Ui32(v274) <= base.Ui32(v276) {
		goto L63
	} else {
		goto L64
	}
L62:
	;
	v408 = base.B2i32(base.Ui32(v274) <= base.Ui32(v276))
	goto L1
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v269)), 0, 4))) = v274
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279)), 0, 4))) = v280 + v273
	v283 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4)))
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	if base.Ui32(v286) <= base.Ui32(v284) {
		goto L62
	} else {
		goto L66
	}
L64:
	;
	goto L65
L65:
	;
	v302 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v303 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v302)), 0, 4))) = v303 + (v276 - v270)
	v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v307)), 0, 4))) = v309
	goto L62
L66:
	;
	v288 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 0, 4)))
	v290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288)), 4, 4)))
	if v261 != v289+v290 {
		goto L62
	} else {
		goto L67
	}
L67:
	;
	v293 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v283)), 0, 4))) = v284 + v293
	v296 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v297 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v296)), 0, 4))) = v297 + v293
	v408 = base.B2i32(base.Ui32(v274) <= base.Ui32(v276))
	goto L1
L68:
	;
	v370 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v371 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4)))
	v372 = v371 + v367
	v373 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v374 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v373)), 0, 4)))
	if base.Ui32(v374) < base.Ui32(v372) {
		v408 = int32(0)
		goto L1
	} else {
		goto L79
	}
L69:
	;
	v317 = int32(2)
	if base.Ui32(l1) < base.Ui32(int32(4448)) {
		v367 = v317
		goto L68
	} else {
		goto L70
	}
L70:
	;
	if base.Ui32(l1-int32(9001)) < base.Ui32(int32(2)) {
		v367 = v317
		goto L68
	} else {
		goto L71
	}
L71:
	;
	v329, v329__h = 0xffff0000ffff, 0xffff0000ffff
	__sv6, __sv6__h = base.Simd_p_i32x4_splat(l1 - int32(65280))
	__sv5, __sv5__h = base.Simd_p_i32x4_replace_lane(__sv6, __sv6__h, int32(1), l1-int32(65504))
	__sv4, __sv4__h = base.Simd_p_i32x4_replace_lane(__sv5, __sv5__h, int32(2), l1&int32(-65538)-int32(131072))
	__sv3, __sv3__h = base.Simd_p_i32x4_replace_lane(__sv4, __sv4__h, int32(3), l1-int32(127744))
	__sv2, __sv2__h = base.Simd_p_fx124(m, l1, 0xffff0700ffff5400, 0xffff01d0ffff01f0, 0x20000002ba4, 0x400000000a, v329, v329__h, __sv3, __sv3__h, 0x700000061, 0x3500000fffe)
	if base.Simd_p_v128_any_true(__sv2, __sv2__h) != 0 {
		goto L72
	} else {
		goto L73
	}
L72:
	;
	v367 = v317
	goto L68
L73:
	;
	goto L74
L74:
	;
	if base.B2i32(l1 != int32(12351))&base.B2i32(base.Ui32(l1-int32(11904)) < base.Ui32(int32(30288))) != 0 {
		v367 = v317
		goto L68
	} else {
		goto L75
	}
L75:
	;
	if l1&int32(-256) == int32(129280) {
		goto L76
	} else {
		goto L77
	}
L76:
	;
	v366 = int32(2)
	goto L78
L77:
	;
	v366 = int32(1)
	goto L78
L78:
	;
	v367 = v366
	goto L68
L79:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370)), 0, 4))) = v372
	v377 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v379 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v377)), 0, 4))) = v378 + v379
	v382 = int32(1)
	v383 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v384 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v383)), 0, 1))))
	if v384 != v382 {
		v408 = v382
		goto L1
	} else {
		goto L80
	}
L80:
	;
	v387 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v388 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4)))
	v389 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v390 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v389)), 0, 4)))
	if base.Ui32(v390) <= base.Ui32(v388) {
		v408 = v382
		goto L1
	} else {
		goto L81
	}
L81:
	;
	v392 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v394 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v395 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 0, 4)))
	v396 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v394)), 4, 4)))
	if v392+v378 != v395+v396 {
		v408 = v382
		goto L1
	} else {
		goto L82
	}
L82:
	;
	v399 = int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v387)), 0, 4))) = v388 + v399
	v402 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v402)), 0, 4))) = v403 + v399
	v408 = v382
	goto L1
}

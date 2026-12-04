package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ToTraditional(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v44 int32
	_ = v44
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v75 int32
	_ = v75
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v109 int32
	_ = v109
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v129 int32
	_ = v129
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v141 int32
	_ = v141
	var v149 int32
	_ = v149
	v3 = int32(0)
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v3
	if l0 == v3 {
		v149 = int32(-173)
	} else {
		v16 = v8 + int32(12)
		v19 = int32(0)
		v22 = m.G0
		v24 = v22 - int32(288)
		m.G0 = v24
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 31, 1))) = uint8(v19)
		v28 = int32(-173)
		if l0 == v19 {
			v135 = v28
		} else {
			if v16 == int32(0) {
				v135 = v28
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 24, 4))) = v33
				v36 = v24 + int32(32)
				v37 = int32(0)
				base.MemoryFill(m, v36, v37, int32(252))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 160, 4))) = int32(3)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 132, 4))) = int32(2)
				v44 = int32(1)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 84, 1))) = uint8(v44)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 68, 4))) = v24 + int32(31)
				v56 = F_GetASN_Items(m, int32(15940496), v36, int32(9), v44, l0, v24+int32(24), l1)
				mBase = m.M
				v59 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 31, 1))))
				if base.Ui32(v44) < base.Ui32(v59) {
					v62 = int32(-140)
				} else {
					v62 = v37
				}
				if v56 != 0 {
					v63 = v56
				} else {
					v63 = v62
				}
				if v63 != 0 {
					v135 = v63
				} else {
					v65 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 136, 4)))
					if v56 != 0 {
						v66 = int32(9)
					} else {
						v66 = v65
					}
					if v66 <= int32(2058777634) {
						switch v66 - int32(2025223203) {
						case 0:
							v80 = int32(-140)
							v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
							if v81 == int32(0) {
								v135 = v80
							} else {
								v84 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 169, 1))))
								if v84 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
									v135 = v132
								} else {
									v135 = v80
								}
							}
						case 1, 2, 3, 4:
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
							v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
							v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
							v135 = v132
						case 5:
							v88 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 225, 1))))
							if v88 == int32(0) {
								v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
								if v93 != 0 {
									v94 = int32(-140)
								} else {
									v94 = int32(0)
								}
								if v94 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
									v135 = v132
								} else {
									v135 = v94
								}
							} else {
								v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 200, 4)))
								v98 = l0 + v97
								v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 208, 4)))
								v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 204, 4)))
								v109 = F_DecodeRsaPssParams(m, v98, v99+(v100-v98), v24+int32(20), v24+int32(16), v24+int32(12))
								mBase = m.M
								if v109 != 0 {
									v135 = int32(-140)
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
									v135 = v132
								}
							}
						default:
							if v66 != int32(826901527) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
								v135 = v132
							} else {
								v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
								if v114 != 0 {
									v115 = int32(-140)
								} else {
									v115 = int32(0)
								}
								if v115 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
									v135 = v132
								} else {
									v135 = v115
								}
							}
						}
					} else {
						if v66 == int32(2058777635) {
							v120 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
							v121 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 169, 1))))
							if v120|v121 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
								v135 = v132
							} else {
								v135 = int32(-140)
							}
						} else {
							if v66 != int32(2140104148) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
								v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
								v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
								v135 = v132
							} else {
								v75 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 197, 1))))
								v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 169, 1))))
								if v75|v76 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8+int32(8))), 0, 4))) = v66
									v129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 236, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4))) = v129 - l0
									v132 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 240, 4)))
									v135 = v132
								} else {
									v135 = int32(-140)
								}
							}
						}
					}
				}
			}
		}
		m.G0 = v24 + int32(288)
		if v135 < int32(0) {
			v149 = v135
		} else {
			v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			if base.Ui32(l1) < base.Ui32(v141+v135) {
				v149 = int32(-132)
			} else {
				if v135 == int32(0) {
					v149 = v135
				} else {
					base.MemoryCopy(m, l0, l0+v141, v135)
					v149 = v135
				}
			}
		}
	}
	m.G0 = v8 + int32(16)
	return v149
}
func F_add_to_class(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v53 int32
	_ = v53
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v103 int32
	_ = v103
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v126 int32
	_ = v126
	var v131 int32
	_ = v131
	var v138 int32
	_ = v138
	var v139 int32
	_ = v139
	var v150 int32
	_ = v150
	var v153 int32
	_ = v153
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v159 int32
	_ = v159
	var v176 int32
	_ = v176
	var v179 int32
	_ = v179
	var v181 int32
	_ = v181
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v198 int32
	_ = v198
	var v203 int32
	_ = v203
	var v204 int32
	_ = v204
	var v210 int32
	_ = v210
	var v215 int32
	_ = v215
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v227 int32
	_ = v227
	var v233 int32
	_ = v233
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v248 int32
	_ = v248
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v261 int32
	_ = v261
	var v263 int32
	_ = v263
	var v265 int32
	_ = v265
	var v266 int32
	_ = v266
	var v271 int32
	_ = v271
	var v272 int32
	_ = v272
	var v277 int32
	_ = v277
	var v279 int32
	_ = v279
	var v285 int32
	_ = v285
	var v292 int32
	_ = v292
	var v294 int32
	_ = v294
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v297 int32
	_ = v297
	var v300 int32
	_ = v300
	var v303 int32
	_ = v303
	var v306 int32
	_ = v306
	var v307 int32
	_ = v307
	var v312 int32
	_ = v312
	var v315 int32
	_ = v315
	var v334 int32
	_ = v334
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v346 int32
	_ = v346
	var v353 int32
	_ = v353
	var v355 int32
	_ = v355
	var v356 int32
	_ = v356
	var v357 int32
	_ = v357
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v373 int32
	_ = v373
	var v376 int32
	_ = v376
	var v386 int32
	_ = v386
	var v387 int32
	_ = v387
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v408 int32
	_ = v408
	var v410 int32
	_ = v410
	var v411 int32
	_ = v411
	var v412 int32
	_ = v412
	var v413 int32
	_ = v413
	var v416 int32
	_ = v416
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v423 int32
	_ = v423
	var v428 int32
	_ = v428
	var v431 int32
	_ = v431
	v11 = int32(255)
	if base.Ui32(v11) <= base.Ui32(l4) {
		v14 = v11
	} else {
		v14 = l4
	}
	v16 = l2 + int32(88)
	if l0&int32(8) == int32(0) {
	} else {
		if l0&int32(655360) == int32(0) {
			if base.Ui32(v14) < base.Ui32(l3) {
			} else {
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
				if (l3+v14)&int32(1) == int32(0) {
					v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26+l3)), 0, 1))))
					v36 = v16 + int32(base.Ui32(v33)>>(uint(int32(3))%32))
					v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))))
					v38 = int32(1)
					v42 = v37 | v38<<(uint(v33&int32(7))%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 0, 1))) = uint8(v42)
					v46 = l3 + v38
				} else {
					v46 = l3
				}
				if l3 == v14 {
				} else {
					v53 = v26 + v46
					v57 = v14 - v46 + int32(1)
					for {
						v63 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
						v64 = int32(3)
						v66 = v16 + int32(base.Ui32(v63)>>(uint(v64)%32))
						v67 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
						v68 = int32(1)
						v69 = int32(7)
						v72 = v67 | v68<<(uint(v63&v69)%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))) = uint8(v72)
						v76 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53+v68)), 0, 1))))
						v79 = v16 + int32(base.Ui32(v76)>>(uint(v64)%32))
						v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))))
						v85 = v80 | v68<<(uint(v76&v69)%32)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v79)), 0, 1))) = uint8(v85)
						v87 = int32(2)
						v90 = v57 - v87
						if v90 != 0 {
							v53 = v53 + v87
							v57 = v90
							continue
						} else {
							break
						}
						break
					}
				}
			}
		} else {
			if base.Ui32(int32(127)) < base.Ui32(l3) {
				if base.Ui32(l4) < base.Ui32(int32(128)) {
				} else {
					v176 = int32(128)
					if base.Ui32(l3) <= base.Ui32(v176) {
						v179 = v176
					} else {
						v179 = l3
					}
					if base.Ui32(v14) < base.Ui32(v179) {
					} else {
						v181 = int32(1)
						v187 = v179
						v191 = v179<<(uint(v181)%32) + int32(16123664)
						for {
							v198 = base.I32_div_s(v187, int32(128))
							v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(int32(1))%32)+int32(16106256))), 0, 2))))
							v204 = int32(8)
							v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+(v203<<(uint(v204)%32)-v198<<(uint(v204)%32)))), 0, 2))))
							v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210*int32(12)+int32(16087488))), 4, 4)))
							v216 = v187 + v215
							if base.Ui32(v216) <= base.Ui32(int32(255)) {
								v221 = v16 + int32(base.Ui32(v216)>>(uint(int32(3))%32))
								v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
								v227 = v222 | int32(1)<<(uint(v216&int32(7))%32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v227)
							} else {
							}
							v233 = v187 + int32(1)
							if v14+v181 != v233 {
								v187 = v233
								v191 = v191 + int32(2)
								continue
							} else {
								break
							}
							break
						}
					}
				}
			} else {
				if base.Ui32(l4) < base.Ui32(l3) {
				} else {
					v94 = int32(127)
					if base.Ui32(v94) <= base.Ui32(l4) {
						v97 = v94
					} else {
						v97 = l4
					}
					if l1&int32(65664) == int32(65536) {
						v103 = l3
						for {
							if base.Ui32(v103-int32(304)) < base.Ui32(int32(2)) {
							} else {
								if v103 == int32(73) {
								} else {
									if v103 == int32(105) {
									} else {
										v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
										v122 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120+v103)), 0, 1))))
										v125 = v16 + int32(base.Ui32(v122)>>(uint(int32(3))%32))
										v126 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))))
										v131 = v126 | int32(1)<<(uint(v122&int32(7))%32)
										*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v125)), 0, 1))) = uint8(v131)
									}
								}
							}
							if base.Ui32(v103) < base.Ui32(v97) {
								v103 = v103 + int32(1)
								continue
							} else {
								break
							}
							break
						}
					} else {
						v138 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
						v139 = l3
						for {
							v150 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v139+v138)), 0, 1))))
							v153 = v16 + int32(base.Ui32(v150)>>(uint(int32(3))%32))
							v154 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))))
							v155 = int32(1)
							v159 = v154 | v155<<(uint(v150&int32(7))%32)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v153)), 0, 1))) = uint8(v159)
							if base.Ui32(v139) < base.Ui32(v97) {
								v139 = v139 + v155
								continue
							} else {
								break
							}
							break
						}
					}
					if base.Ui32(l4) < base.Ui32(int32(128)) {
					} else {
						v176 = int32(128)
						if base.Ui32(l3) <= base.Ui32(v176) {
							v179 = v176
						} else {
							v179 = l3
						}
						if base.Ui32(v14) < base.Ui32(v179) {
						} else {
							v181 = int32(1)
							v187 = v179
							v191 = v179<<(uint(v181)%32) + int32(16123664)
							for {
								v198 = base.I32_div_s(v187, int32(128))
								v203 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(int32(1))%32)+int32(16106256))), 0, 2))))
								v204 = int32(8)
								v210 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191+(v203<<(uint(v204)%32)-v198<<(uint(v204)%32)))), 0, 2))))
								v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210*int32(12)+int32(16087488))), 4, 4)))
								v216 = v187 + v215
								if base.Ui32(v216) <= base.Ui32(int32(255)) {
									v221 = v16 + int32(base.Ui32(v216)>>(uint(int32(3))%32))
									v222 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))))
									v227 = v222 | int32(1)<<(uint(v216&int32(7))%32)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v221)), 0, 1))) = uint8(v227)
								} else {
								}
								v233 = v187 + int32(1)
								if v14+v181 != v233 {
									v187 = v233
									v191 = v191 + int32(2)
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
	}
	v246 = v14 + int32(1)
	v247 = int32(3)
	v248 = int32(base.Ui32(v246) >> (uint(v247) % 32))
	v250 = l3 + int32(7)
	v252 = int32(base.Ui32(v250) >> (uint(v247) % 32))
	if base.Ui32(v252) < base.Ui32(v248) {
		v254 = v248 - v252
		if v254 != 0 {
			base.MemoryFill(m, v252+l2+int32(88), int32(255), v254)
		} else {
		}
		v261 = v246 & int32(504)
		v263 = v250 & int32(-8)
		if base.Ui32(v263) <= base.Ui32(l3) {
		} else {
			v265 = int32(1)
			v266 = l3 + v265
			if l3&v265 != 0 {
				v271 = v16 + int32(base.Ui32(l3)>>(uint(int32(3))%32))
				v272 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))))
				v277 = v272 | int32(1)<<(uint(l3&int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v271)), 0, 1))) = uint8(v277)
				v279 = v266
			} else {
				v279 = l3
			}
			if v266 == v263 {
			} else {
				v285 = v279
				for {
					v292 = int32(3)
					v294 = v16 + int32(base.Ui32(v285)>>(uint(v292)%32))
					v295 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))))
					v296 = int32(1)
					v297 = int32(7)
					v300 = v295 | v296<<(uint(v285&v297)%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v294)), 0, 1))) = uint8(v300)
					v303 = v285 + v296
					v306 = v16 + int32(base.Ui32(v303)>>(uint(v292)%32))
					v307 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))))
					v312 = v307 | v296<<(uint(v303&v297)%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v306)), 0, 1))) = uint8(v312)
					v315 = v285 + int32(2)
					if v263 != v315 {
						v285 = v315
						continue
					} else {
						break
					}
					break
				}
			}
		}
		if base.Ui32(v14) < base.Ui32(v261) {
		} else {
			if v14&int32(1) == int32(0) {
				v334 = v16 + int32(base.Ui32(v246)>>(uint(int32(3))%32))
				v335 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))))
				v336 = int32(1)
				v337 = v335 | v336
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v334)), 0, 1))) = uint8(v337)
				v341 = v261 | v336
			} else {
				v341 = v261
			}
			if v14 == v261 {
			} else {
				v346 = v341
				for {
					v353 = int32(3)
					v355 = v16 + int32(base.Ui32(v346)>>(uint(v353)%32))
					v356 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))))
					v357 = int32(1)
					v358 = int32(7)
					v361 = v356 | v357<<(uint(v346&v358)%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v355)), 0, 1))) = uint8(v361)
					v364 = v346 + v357
					v367 = v16 + int32(base.Ui32(v364)>>(uint(v353)%32))
					v368 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))))
					v373 = v368 | v357<<(uint(v364&v358)%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v367)), 0, 1))) = uint8(v373)
					v376 = v346 + int32(2)
					if v246 != v376 {
						v346 = v376
						continue
					} else {
						break
					}
					break
				}
			}
		}
	} else {
		if base.Ui32(v14) < base.Ui32(l3) {
		} else {
			if (l3+v14)&int32(1) == int32(0) {
				v386 = v16 + int32(base.Ui32(l3)>>(uint(int32(3))%32))
				v387 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))))
				v388 = int32(1)
				v392 = v387 | v388<<(uint(l3&int32(7))%32)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v386)), 0, 1))) = uint8(v392)
				v396 = l3 + v388
			} else {
				v396 = l3
			}
			if l3 == v14 {
			} else {
				v398 = v396
				for {
					v408 = int32(3)
					v410 = v16 + int32(base.Ui32(v398)>>(uint(v408)%32))
					v411 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))))
					v412 = int32(1)
					v413 = int32(7)
					v416 = v411 | v412<<(uint(v398&v413)%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v410)), 0, 1))) = uint8(v416)
					v419 = v398 + v412
					v422 = v16 + int32(base.Ui32(v419)>>(uint(v408)%32))
					v423 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))))
					v428 = v423 | v412<<(uint(v419&v413)%32)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v422)), 0, 1))) = uint8(v428)
					v431 = v398 + int32(2)
					if v246 != v431 {
						v398 = v431
						continue
					} else {
						break
					}
					break
				}
			}
		}
	}
	return
}
func F_read_to_buffer(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v7 int64
	_ = v7
	var v9 int64
	_ = v9
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v28 int64
	_ = v28
	var v36 int64
	_ = v36
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.Ui64(v6) < base.Ui64(v7) {
		v9 = v6
	} else {
		v9 = v7
	}
	if v9 != int64(0) {
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
		v15 = l2 * base.I32_wrap_i64(v9)
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		v17 = F_my_b_pread(m, l0, v13, v15, v16)
		mBase = m.M
		v20 = m.ExcPending
		if v20 != 0 {
			return int64(0)
		} else {
			if v17 != 0 {
				v36 = int64(-1)
			} else {
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v9
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v22
				v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v24 + base.I64_extend_i32_u(v15)
				v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v28 - v9
				v36 = v9 * base.I64_extend_i32_u(l2)
			}
			return v36
		}
	} else {
		v36 = v9 * base.I64_extend_i32_u(l2)
		return v36
	}
}
func F_read_to_buffer_varlen_1(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v16 int64
	_ = v16
	var v17 int64
	_ = v17
	var v19 int64
	_ = v19
	var v22 int64
	_ = v22
	var v23 int32
	_ = v23
	var v28 int64
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int64
	_ = v34
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int64
	_ = v42
	var v44 int64
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int64
	_ = v49
	var v50 int64
	_ = v50
	var v51 int64
	_ = v51
	var v59 int32
	_ = v59
	var v61 int64
	_ = v61
	var v79 int64
	_ = v79
	v6 = int32(0)
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))) = uint16(v6)
	v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	if base.Ui64(v16) < base.Ui64(v17) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v12 + int32(16)
	return v79
L2:
	;
	v19 = v16
	goto L4
L3:
	;
	v19 = v17
	goto L4
L4:
	;
	if v19 != int64(0) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v22 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v28 = v22
	v32 = v23
	v33 = int32(2)
	goto L8
L6:
	;
	goto L7
L7:
	;
	v79 = v19 * base.I64_extend_i32_u(l2)
	goto L1
L8:
	;
	v34 = int64(-1)
	v38 = F_my_b_pread(m, l0, v12+int32(14), int32(2), v28)
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 8))) = v19
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v59
	v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v61 - v19
	goto L7
L10:
	;
	return int64(0)
L11:
	;
	if v38 != 0 {
		v79 = v34
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v44 = v42 + int64(2)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v44
	v46 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))))
	v47 = F_my_b_pread(m, l0, v32, v46, v44)
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L10
	} else {
		goto L13
	}
L13:
	;
	if v47 != 0 {
		v79 = v34
		goto L1
	} else {
		goto L14
	}
L14:
	;
	v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v50 = int64(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 14, 2))))
	v51 = v49 + v50
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v51
	if base.Ui64(base.I64_extend_i32_u(v33)) <= base.Ui64(v19) {
		v28 = v51
		v32 = l2 + v32
		v33 = v33 + int32(1)
		goto L8
	} else {
		goto L15
	}
L15:
	;
	goto L9
}

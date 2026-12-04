package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z40row_sel_field_store_in_mysql_format_funcPhPK17mysql_row_templ_tPKhm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38, v38__h uint64
	_, _ = v38, v38__h
	var v41, v41__h uint64
	_, _ = v41, v41__h
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v100 int32
	_ = v100
	var v101 int32
	_ = v101
	var v105 int32
	_ = v105
	var v126 int32
	_ = v126
	var v130 int32
	_ = v130
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v141 int32
	_ = v141
	var v143 int32
	_ = v143
	var v145 int32
	_ = v145
	var v147 int32
	_ = v147
	var v149 int32
	_ = v149
	var v160 int32
	_ = v160
	var v162 int32
	_ = v162
	var v172 int32
	_ = v172
	var v177 int32
	_ = v177
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v187 int32
	_ = v187
	var v191 int32
	_ = v191
	var v211 int32
	_ = v211
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v222 int32
	_ = v222
	var v229 int32
	_ = v229
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	var v233 int32
	_ = v233
	var v241 int32
	_ = v241
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v246 int32
	_ = v246
	var v247 int32
	_ = v247
	var v250 int32
	_ = v250
	var v258 int32
	_ = v258
	var v261 int32
	_ = v261
	var v264 int32
	_ = v264
	var v274 int32
	_ = v274
	var v279 int32
	_ = v279
	var v284 int32
	_ = v284
	var v288 int32
	_ = v288
	var v289 int32
	_ = v289
	var v293 int32
	_ = v293
	var v307 int32
	_ = v307
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v314 int32
	_ = v314
	var v326 int32
	_ = v326
	var v328 int32
	_ = v328
	var v334 int32
	_ = v334
	var v339 int32
	_ = v339
	var v340 int32
	_ = v340
	var v341 int32
	_ = v341
	var v347 int32
	_ = v347
	var v348 int32
	_ = v348
	var v349 int32
	_ = v349
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v357 int32
	_ = v357
	var v359 int32
	_ = v359
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v378 int32
	_ = v378
	var v380 int32
	_ = v380
	var v382 int32
	_ = v382
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v392 int32
	_ = v392
	var v394 int32
	_ = v394
	var v398 int32
	_ = v398
	var v400 int32
	_ = v400
	var v404 int32
	_ = v404
	var v406 int32
	_ = v406
	var v410 int32
	_ = v410
	var v412 int32
	_ = v412
	var v416 int32
	_ = v416
	var v418 int32
	_ = v418
	var v419 int32
	_ = v419
	var v422 int32
	_ = v422
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v440 int32
	_ = v440
	var v442 int32
	_ = v442
	v11 = l0 + l3
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
	switch v12 - int32(1) {
	case 0, 3, 11:
		v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 44, 4)))
		if v51 == int32(15) {
			v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 48, 4)))
			v55 = F__Z28row_mysql_store_true_var_lenPhmm(m, l0, l3, v54)
			mBase = m.M
			v56 = m.ExcPending
			if v56 != 0 {
				return
			} else {
				if l3 == int32(0) {
					return
				} else {
					base.MemoryCopy(m, v55, l2, l3)
					return
				}
			}
		} else {
			v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
			if l3 != 0 {
				base.MemoryCopy(m, l0, l2, l3)
			} else {
			}
			if l3 == v60 {
				return
			} else {
				v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 40, 4)))
				if v63 == int32(3) {
					v66 = v60 - l3
					if v66 == int32(0) {
						return
					} else {
						base.MemoryFill(m, v11, int32(0), v66)
						return
					}
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
					switch v71 - int32(2) {
					case 0:
						v84 = int32(2)
						if l3&int32(1) == int32(0) {
							v95 = v84
							v96 = v11
						} else {
							if base.Ui32(v60) <= base.Ui32(l3) {
								v95 = v84
								v96 = v11
							} else {
								v90 = int32(32)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 1))) = uint8(v90)
								v94 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
								v95 = v94
								v96 = v11 + int32(1)
							}
						}
						F__Z17row_mysql_pad_colmPhm(m, v95, v96, l0+v60-v96)
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
							return
						} else {
							return
						}
					default:
						v95 = v71
						v96 = v11
						F__Z17row_mysql_pad_colmPhm(m, v95, v96, l0+v60-v96)
						mBase = m.M
						v100 = m.ExcPending
						if v100 != 0 {
							return
						} else {
							return
						}
					case 2:
						if l3&int32(3) == int32(0) {
							v95 = int32(4)
							v96 = v11
							F__Z17row_mysql_pad_colmPhm(m, v95, v96, l0+v60-v96)
							mBase = m.M
							v100 = m.ExcPending
							if v100 != 0 {
								return
							} else {
								return
							}
						} else {
							F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8891127), int32(8704266), int32(2857))
							mBase = m.M
							v83 = m.ExcPending
							if v83 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						}
					}
				}
			}
		}
	default:
		if l3 == int32(0) {
		} else {
			base.MemoryCopy(m, l0, l2, l3)
		}
		return
	case 4:
		v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		if v101 != 0 {
			base.MemoryFill(m, l0, int32(0), v101)
		} else {
		}
		v105 = v101 - int32(8)
		if base.B2i32(base.Ui32(v105) <= base.Ui32(int32(1)))&base.B2i32(base.Ui32(int32(256)) <= base.Ui32(l3)) == int32(0) {
			if base.B2i32(base.Ui32(v105) <= base.Ui32(int32(2)))&base.B2i32(base.Ui32(int32(65536)) <= base.Ui32(l3)) != 0 {
				F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812478), int32(8704083), int32(189))
				mBase = m.M
				v216 = m.ExcPending
				if v216 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.B2i32(base.Ui32(v105) <= base.Ui32(int32(3)))&base.B2i32(base.Ui32(int32(16777216)) <= base.Ui32(l3)) != 0 {
					F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812513), int32(8704083), int32(190))
					mBase = m.M
					v221 = m.ExcPending
					if v221 != 0 {
						return
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v126 = v101 & int32(7)
					if v126 == int32(0) {
						v147 = l0
						v149 = l3
					} else {
						v130 = l0
						v132 = l3
						v135 = v126
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 1))) = uint8(v132)
							v140 = int32(1)
							v141 = v130 + v140
							v143 = int32(base.Ui32(v132) >> (uint(int32(8)) % 32))
							v145 = v135 - v140
							if v145 != 0 {
								v130 = v141
								v132 = v143
								v135 = v145
								continue
							} else {
								break
							}
							break
						}
						v147 = v141
						v149 = v143
					}
					if base.Ui32(int32(7)) <= base.Ui32(v101-int32(9)) {
						v160 = v147
						v162 = v149
						for {
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160)), 0, 1))) = uint8(v162)
							v172 = int32(0)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(4))), 0, 4))) = v172
							v177 = int32(base.Ui32(v162) >> (uint(int32(24)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(3))), 0, 1))) = uint8(v177)
							v182 = int32(base.Ui32(v162) >> (uint(int32(16)) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(2))), 0, 1))) = uint8(v182)
							v186 = int32(8)
							v187 = int32(base.Ui32(v162) >> (uint(v186) % 32))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v160+int32(1))), 0, 1))) = uint8(v187)
							v191 = v160 + v186
							if v191 != l0+v105 {
								v160 = v191
								v162 = v172
								continue
							} else {
								break
							}
							break
						}
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v101-int32(8))), 0, 4))) = l2
					return
				}
			}
		} else {
			F__Z23ut_dbg_assertion_failedPKcS0_j(m, int32(8812449), int32(8704083), int32(188))
			mBase = m.M
			v211 = m.ExcPending
			if v211 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	case 5:
		if base.Ui32(l3) < base.Ui32(int32(16)) {
			v326 = l2
			v328 = v11
			v334 = (v328 - l0) & int32(7)
			if v334 == int32(0) {
				v357 = v328
				v359 = v326
			} else {
				v339 = v328
				v340 = v334
				v341 = v326
				for {
					v347 = int32(1)
					v348 = v339 - v347
					v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v349)
					v352 = v341 + v347
					v354 = v340 - v347
					if v354 != 0 {
						v339 = v348
						v340 = v354
						v341 = v352
						continue
					} else {
						break
					}
					break
				}
				v357 = v348
				v359 = v352
			}
			if base.Ui32(int32(-8)) < base.Ui32(l0-v328) {
			} else {
				v370 = v357
				v372 = v359
				for {
					v378 = int32(1)
					v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v378)), 0, 1))) = uint8(v380)
					v382 = int32(2)
					v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v378)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v382)), 0, 1))) = uint8(v386)
					v388 = int32(3)
					v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v382)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v388)), 0, 1))) = uint8(v392)
					v394 = int32(4)
					v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v388)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v394)), 0, 1))) = uint8(v398)
					v400 = int32(5)
					v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v394)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v400)), 0, 1))) = uint8(v404)
					v406 = int32(6)
					v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v400)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v406)), 0, 1))) = uint8(v410)
					v412 = int32(7)
					v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v406)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v412)), 0, 1))) = uint8(v416)
					v418 = int32(8)
					v419 = v370 - v418
					v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v412)), 0, 1))))
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v422)
					if l0 != v419 {
						v370 = v419
						v372 = v372 + v418
						continue
					} else {
						break
					}
					break
				}
			}
		} else {
			if base.B2i32(base.Ui32(l2) < base.Ui32(v11))&base.B2i32(base.Ui32(l0) < base.Ui32(l2+l3)) != 0 {
				v326 = l2
				v328 = v11
				v334 = (v328 - l0) & int32(7)
				if v334 == int32(0) {
					v357 = v328
					v359 = v326
				} else {
					v339 = v328
					v340 = v334
					v341 = v326
					for {
						v347 = int32(1)
						v348 = v339 - v347
						v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v349)
						v352 = v341 + v347
						v354 = v340 - v347
						if v354 != 0 {
							v339 = v348
							v340 = v354
							v341 = v352
							continue
						} else {
							break
						}
						break
					}
					v357 = v348
					v359 = v352
				}
				if base.Ui32(int32(-8)) < base.Ui32(l0-v328) {
				} else {
					v370 = v357
					v372 = v359
					for {
						v378 = int32(1)
						v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v378)), 0, 1))) = uint8(v380)
						v382 = int32(2)
						v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v378)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v382)), 0, 1))) = uint8(v386)
						v388 = int32(3)
						v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v382)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v388)), 0, 1))) = uint8(v392)
						v394 = int32(4)
						v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v388)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v394)), 0, 1))) = uint8(v398)
						v400 = int32(5)
						v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v394)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v400)), 0, 1))) = uint8(v404)
						v406 = int32(6)
						v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v400)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v406)), 0, 1))) = uint8(v410)
						v412 = int32(7)
						v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v406)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v412)), 0, 1))) = uint8(v416)
						v418 = int32(8)
						v419 = v370 - v418
						v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v412)), 0, 1))))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v422)
						if l0 != v419 {
							v370 = v419
							v372 = v372 + v418
							continue
						} else {
							break
						}
						break
					}
				}
			} else {
				v24 = l3 & int32(-16)
				v29 = l2
				v35 = v11 - int32(16)
				v36 = v24
				for {
					v37 = int32(0)
					base.Simd_p_fx196(m, v29, v35, 0x0, 0x0)
					v44 = int32(16)
					v49 = v36 - v44
					if v49 != 0 {
						v29 = v29 + v44
						v35 = v35 - v44
						v36 = v49
						continue
					} else {
						break
					}
					break
				}
				if l3 == v24 {
				} else {
					v326 = l2 + v24
					v328 = v11 - v24
					v334 = (v328 - l0) & int32(7)
					if v334 == int32(0) {
						v357 = v328
						v359 = v326
					} else {
						v339 = v328
						v340 = v334
						v341 = v326
						for {
							v347 = int32(1)
							v348 = v339 - v347
							v349 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v341)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v348)), 0, 1))) = uint8(v349)
							v352 = v341 + v347
							v354 = v340 - v347
							if v354 != 0 {
								v339 = v348
								v340 = v354
								v341 = v352
								continue
							} else {
								break
							}
							break
						}
						v357 = v348
						v359 = v352
					}
					if base.Ui32(int32(-8)) < base.Ui32(l0-v328) {
					} else {
						v370 = v357
						v372 = v359
						for {
							v378 = int32(1)
							v380 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v378)), 0, 1))) = uint8(v380)
							v382 = int32(2)
							v386 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v378)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v382)), 0, 1))) = uint8(v386)
							v388 = int32(3)
							v392 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v382)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v388)), 0, 1))) = uint8(v392)
							v394 = int32(4)
							v398 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v388)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v394)), 0, 1))) = uint8(v398)
							v400 = int32(5)
							v404 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v394)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v400)), 0, 1))) = uint8(v404)
							v406 = int32(6)
							v410 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v400)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v406)), 0, 1))) = uint8(v410)
							v412 = int32(7)
							v416 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v406)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v370-v412)), 0, 1))) = uint8(v416)
							v418 = int32(8)
							v419 = v370 - v418
							v422 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v372+v412)), 0, 1))))
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v419)), 0, 1))) = uint8(v422)
							if l0 != v419 {
								v370 = v419
								v372 = v372 + v418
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
		v437 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 64, 4)))
		if v437 != 0 {
		} else {
			v439 = v11 - int32(1)
			v440 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))))
			v442 = v440 ^ int32(128)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 1))) = uint8(v442)
		}
		return
	case 12:
		if l3 != 0 {
			base.MemoryCopy(m, l0, l2, l3)
		} else {
		}
		v307 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 56, 4)))
		if v307 != int32(1) {
			return
		} else {
			v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 60, 4)))
			if v310 == int32(1) {
				return
			} else {
				v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
				v314 = v313 - l3
				if v314 == int32(0) {
					return
				} else {
					base.MemoryFill(m, v11, int32(32), v314)
					return
				}
			}
		}
	case 13:
		v222 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
		if v222 != 0 {
			base.MemoryFill(m, l0, int32(0), v222)
		} else {
		}
		v229 = v222 & int32(7)
		if v229 != 0 {
			v230 = l0
			v231 = v229
			v233 = l3
			for {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v230)), 0, 1))) = uint8(v233)
				v241 = int32(1)
				v242 = v230 + v241
				v244 = int32(base.Ui32(v233) >> (uint(int32(8)) % 32))
				v246 = v231 - v241
				if v246 != 0 {
					v230 = v242
					v231 = v246
					v233 = v244
					continue
				} else {
					break
				}
				break
			}
			v247 = v242
			v250 = v244
		} else {
			v247 = l0
			v250 = l3
		}
		v258 = l0 + v222 - int32(8)
		if base.Ui32(int32(7)) <= base.Ui32(v222-int32(9)) {
			v261 = v247
			v264 = v250
			for {
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261)), 0, 1))) = uint8(v264)
				v274 = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(4))), 0, 4))) = v274
				v279 = int32(base.Ui32(v264) >> (uint(int32(24)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(3))), 0, 1))) = uint8(v279)
				v284 = int32(base.Ui32(v264) >> (uint(int32(16)) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(2))), 0, 1))) = uint8(v284)
				v288 = int32(8)
				v289 = int32(base.Ui32(v264) >> (uint(v288) % 32))
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v261+int32(1))), 0, 1))) = uint8(v289)
				v293 = v261 + v288
				if v293 != v258 {
					v261 = v293
					v264 = v274
					continue
				} else {
					break
				}
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v258)), 0, 4))) = l2
		return
	}
}
func F__Z45fix_semijoin_strategies_for_picked_join_orderP4JOIN(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v9 int64
	_ = v9
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v43, v43__h uint64
	_, _ = v43, v43__h
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v83 int32
	_ = v83
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v102 int32
	_ = v102
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v112 int32
	_ = v112
	var v114 int32
	_ = v114
	var v116 int32
	_ = v116
	var v118 int32
	_ = v118
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v133 int32
	_ = v133
	var v146 int32
	_ = v146
	var v151 int64
	_ = v151
	var v155 int64
	_ = v155
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v167 int32
	_ = v167
	var v169 int32
	_ = v169
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v177 int64
	_ = v177
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v183 int32
	_ = v183
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v196 int32
	_ = v196
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v211 int32
	_ = v211
	var v246 int32
	_ = v246
	var v249 int32
	_ = v249
	var v253 int32
	_ = v253
	var v256 float64
	_ = v256
	var v259 float64
	_ = v259
	var v261 float64
	_ = v261
	var v265 float64
	_ = v265
	var v269 float64
	_ = v269
	var v274 int32
	_ = v274
	var v277 int32
	_ = v277
	var v282 int32
	_ = v282
	var v285 int32
	_ = v285
	var v320 int32
	_ = v320
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v328 int32
	_ = v328
	var v329 int32
	_ = v329
	var v332 int32
	_ = v332
	var v340 int32
	_ = v340
	var v345 int32
	_ = v345
	var v352 int32
	_ = v352
	var v354 int32
	_ = v354
	var v355 int32
	_ = v355
	var v358 int32
	_ = v358
	var v361 int32
	_ = v361
	var v362 int32
	_ = v362
	var v363 int32
	_ = v363
	var v364 int32
	_ = v364
	var v367 int32
	_ = v367
	var v374 int32
	_ = v374
	var v378 int32
	_ = v378
	var v385 int32
	_ = v385
	var v386 int32
	_ = v386
	var v388 int32
	_ = v388
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v429 int32
	_ = v429
	var v435 int32
	_ = v435
	var v441 int32
	_ = v441
	var v442 int32
	_ = v442
	var v445 int32
	_ = v445
	var v446 int32
	_ = v446
	var v450 int32
	_ = v450
	var v456 int32
	_ = v456
	var v457 int32
	_ = v457
	var v461 int32
	_ = v461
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
	var v469 int64
	_ = v469
	var v474 int32
	_ = v474
	var v475 int32
	_ = v475
	var v478 int32
	_ = v478
	var v479 int64
	_ = v479
	var v484 int32
	_ = v484
	var v485 int32
	_ = v485
	var v487 int32
	_ = v487
	var v490 int32
	_ = v490
	var v494 int32
	_ = v494
	var v500 int32
	_ = v500
	var v503 int64
	_ = v503
	var v504 int32
	_ = v504
	var v508 int32
	_ = v508
	var v509 int32
	_ = v509
	var v510 int64
	_ = v510
	var v553 int32
	_ = v553
	var v554 int64
	_ = v554
	var v559 int32
	_ = v559
	var v560 int32
	_ = v560
	var v562 int32
	_ = v562
	var v565 int32
	_ = v565
	var v569 int32
	_ = v569
	var v575 int32
	_ = v575
	var v576 int32
	_ = v576
	var v579 int32
	_ = v579
	var v583 int32
	_ = v583
	var v589 int32
	_ = v589
	var v590 int32
	_ = v590
	var v591 int32
	_ = v591
	var v594 int32
	_ = v594
	var v595 int32
	_ = v595
	var v596 int32
	_ = v596
	var v597 int32
	_ = v597
	var v601 int32
	_ = v601
	var v602 int32
	_ = v602
	var v603 int32
	_ = v603
	var v605 int32
	_ = v605
	var v607 int32
	_ = v607
	var v609 int32
	_ = v609
	var v610 int32
	_ = v610
	var v612 int32
	_ = v612
	var v614 int32
	_ = v614
	var v623 int32
	_ = v623
	var v625 int32
	_ = v625
	var v628 int32
	_ = v628
	var v661 int32
	_ = v661
	var v663 int32
	_ = v663
	var v665 int32
	_ = v665
	var v668 float64
	_ = v668
	var v671 float64
	_ = v671
	var v673 float64
	_ = v673
	var v677 float64
	_ = v677
	var v681 float64
	_ = v681
	var v685 int32
	_ = v685
	var v688 int32
	_ = v688
	var v727 int32
	_ = v727
	var v731 int32
	_ = v731
	var v733 int32
	_ = v733
	var v736 int32
	_ = v736
	var v738 int32
	_ = v738
	var v742 float64
	_ = v742
	var v743 float64
	_ = v743
	var v744 float64
	_ = v744
	var v747 int32
	_ = v747
	var v754 int32
	_ = v754
	var v756 int32
	_ = v756
	var v761 int64
	_ = v761
	var v791 int32
	_ = v791
	var v792 int32
	_ = v792
	var v793 int64
	_ = v793
	var v794 int64
	_ = v794
	var v798 int32
	_ = v798
	var v808 int64
	_ = v808
	var v840 int32
	_ = v840
	var v841 int32
	_ = v841
	var v847 int64
	_ = v847
	var v849 int32
	_ = v849
	var v851 int32
	_ = v851
	var v869 int64
	_ = v869
	var v886 int32
	_ = v886
	var v887 int32
	_ = v887
	var v888 int64
	_ = v888
	var v889 int64
	_ = v889
	var v894 int32
	_ = v894
	var v895 int32
	_ = v895
	var v937 int32
	_ = v937
	var v938, v938__h uint64
	_, _ = v938, v938__h
	var v939 int64
	_ = v939
	var v941 int32
	_ = v941
	var v966 int32
	_ = v966
	var v994 int32
	_ = v994
	var v995 int32
	_ = v995
	var v998 int32
	_ = v998
	var v1006 int32
	_ = v1006
	var v1011 int32
	_ = v1011
	var v1018 int32
	_ = v1018
	var v1020 int32
	_ = v1020
	var v1021 int32
	_ = v1021
	var v1024 int32
	_ = v1024
	var v1027 int32
	_ = v1027
	var v1028 int32
	_ = v1028
	var v1029 int32
	_ = v1029
	var v1030 int32
	_ = v1030
	var v1033 int32
	_ = v1033
	var v1040 int32
	_ = v1040
	var v1044 int32
	_ = v1044
	var v1051 int32
	_ = v1051
	var v1052 int32
	_ = v1052
	var v1054 int32
	_ = v1054
	var v1056 int32
	_ = v1056
	var v1058 int32
	_ = v1058
	var v1061 int32
	_ = v1061
	var v1067 float64
	_ = v1067
	var v1068 int64
	_ = v1068
	var v1099 int32
	_ = v1099
	var v1100 int32
	_ = v1100
	var v1103 int32
	_ = v1103
	var v1110 int32
	_ = v1110
	var v1115 int32
	_ = v1115
	var v1121 int32
	_ = v1121
	var v1122 int32
	_ = v1122
	var v1123 int32
	_ = v1123
	var v1126 int32
	_ = v1126
	var v1129 int32
	_ = v1129
	var v1133 int32
	_ = v1133
	var v1137 int32
	_ = v1137
	var v1139 int32
	_ = v1139
	var v1140 int32
	_ = v1140
	var v1142 int32
	_ = v1142
	var v1144 int32
	_ = v1144
	var v1146 int32
	_ = v1146
	var v1148 int32
	_ = v1148
	var v1149 int32
	_ = v1149
	var v1150 int32
	_ = v1150
	var v1153 int32
	_ = v1153
	var v1158 int32
	_ = v1158
	var v1159 int64
	_ = v1159
	var v1164 int32
	_ = v1164
	var v1165 int32
	_ = v1165
	var v1171 int32
	_ = v1171
	var v1172 int64
	_ = v1172
	var v1177 int32
	_ = v1177
	var v1178 int32
	_ = v1178
	var v1181 int32
	_ = v1181
	var v1187 int32
	_ = v1187
	var v1189 int32
	_ = v1189
	var v1195 int32
	_ = v1195
	var v1196 int32
	_ = v1196
	var v1197 int32
	_ = v1197
	var v1198 int32
	_ = v1198
	var v1199 int32
	_ = v1199
	var v1200 float64
	_ = v1200
	var v1203 int64
	_ = v1203
	var v1205 int32
	_ = v1205
	var v1211 int32
	_ = v1211
	var v1256 int32
	_ = v1256
	var v1257 int64
	_ = v1257
	var v1262 int32
	_ = v1262
	var v1263 int32
	_ = v1263
	var v1266 int32
	_ = v1266
	var v1272 int32
	_ = v1272
	var v1277 int32
	_ = v1277
	var v1311 int32
	_ = v1311
	var v1313 int32
	_ = v1313
	var v1316 int32
	_ = v1316
	var v1352 int32
	_ = v1352
	var v1354 int32
	_ = v1354
	var v1355 int32
	_ = v1355
	var v1359 int32
	_ = v1359
	var v1364 int32
	_ = v1364
	var v1365, v1365__h uint64
	_, _ = v1365, v1365__h
	var v1366 int64
	_ = v1366
	var v1368 int32
	_ = v1368
	var v1393 int32
	_ = v1393
	var v1420 int32
	_ = v1420
	var v1422 int32
	_ = v1422
	var v1426 float64
	_ = v1426
	var v1427 float64
	_ = v1427
	var v1429 int32
	_ = v1429
	var v1432 int32
	_ = v1432
	var v1434 int32
	_ = v1434
	var v1439 int64
	_ = v1439
	var v1469 int32
	_ = v1469
	var v1470 int32
	_ = v1470
	var v1471 int64
	_ = v1471
	var v1472 int64
	_ = v1472
	var v1476 int32
	_ = v1476
	var v1486 int64
	_ = v1486
	var v1518 int32
	_ = v1518
	var v1519 int32
	_ = v1519
	var v1522 int32
	_ = v1522
	var v1530 int32
	_ = v1530
	var v1535 int32
	_ = v1535
	var v1542 int32
	_ = v1542
	var v1544 int32
	_ = v1544
	var v1545 int32
	_ = v1545
	var v1548 int32
	_ = v1548
	var v1551 int32
	_ = v1551
	var v1552 int32
	_ = v1552
	var v1553 int32
	_ = v1553
	var v1554 int32
	_ = v1554
	var v1557 int32
	_ = v1557
	var v1564 int32
	_ = v1564
	var v1568 int32
	_ = v1568
	var v1575 int32
	_ = v1575
	var v1576 int32
	_ = v1576
	var v1578 int32
	_ = v1578
	var v1580 int32
	_ = v1580
	var v1583 int32
	_ = v1583
	var v1589 float64
	_ = v1589
	var v1590 int64
	_ = v1590
	var v1609 float64
	_ = v1609
	var v1621 int32
	_ = v1621
	var v1622 int32
	_ = v1622
	var v1625 int32
	_ = v1625
	var v1632 int32
	_ = v1632
	var v1637 int32
	_ = v1637
	var v1643 int32
	_ = v1643
	var v1644 int32
	_ = v1644
	var v1645 int32
	_ = v1645
	var v1648 int32
	_ = v1648
	var v1651 int32
	_ = v1651
	var v1655 int32
	_ = v1655
	var v1659 int32
	_ = v1659
	var v1661 int32
	_ = v1661
	var v1662 int32
	_ = v1662
	var v1664 int32
	_ = v1664
	var v1666 int32
	_ = v1666
	var v1668 int32
	_ = v1668
	var v1670 int32
	_ = v1670
	var v1671 int32
	_ = v1671
	var v1672 int32
	_ = v1672
	var v1675 int32
	_ = v1675
	var v1676 float64
	_ = v1676
	var v1677 int32
	_ = v1677
	var v1680 int32
	_ = v1680
	var v1686 int32
	_ = v1686
	var v1687 int64
	_ = v1687
	var v1692 int32
	_ = v1692
	var v1693 int32
	_ = v1693
	var v1700 int32
	_ = v1700
	var v1701 int64
	_ = v1701
	var v1706 int32
	_ = v1706
	var v1707 int32
	_ = v1707
	var v1711 int32
	_ = v1711
	var v1712 int32
	_ = v1712
	var v1713 float64
	_ = v1713
	var v1718 int32
	_ = v1718
	var v1724 int32
	_ = v1724
	var v1728 int32
	_ = v1728
	var v1734 int32
	_ = v1734
	var v1735 int32
	_ = v1735
	var v1736 int32
	_ = v1736
	var v1737 int32
	_ = v1737
	var v1738 float64
	_ = v1738
	var v1743 int32
	_ = v1743
	var v1744 int32
	_ = v1744
	var v1747 int32
	_ = v1747
	var v1748 int32
	_ = v1748
	var v1749 int32
	_ = v1749
	var v1750 float64
	_ = v1750
	var v1753 int32
	_ = v1753
	var v1754 int64
	_ = v1754
	var v1756 int32
	_ = v1756
	var v1762 int32
	_ = v1762
	var v1764 float64
	_ = v1764
	var v1809 int32
	_ = v1809
	var v1810 int64
	_ = v1810
	var v1815 int32
	_ = v1815
	var v1816 int32
	_ = v1816
	var v1819 int32
	_ = v1819
	var v1822 int32
	_ = v1822
	var v1858 int32
	_ = v1858
	var v1859 int32
	_ = v1859
	var v1861 int32
	_ = v1861
	var v1862, v1862__h uint64
	_, _ = v1862, v1862__h
	var v1863 int64
	_ = v1863
	var v1865 int32
	_ = v1865
	var v1890 int32
	_ = v1890
	var v1917 int32
	_ = v1917
	var v1919 int32
	_ = v1919
	var v1921 int32
	_ = v1921
	var v1925 float64
	_ = v1925
	var v1926 float64
	_ = v1926
	var v1928 int32
	_ = v1928
	var v1931 int32
	_ = v1931
	var v1933 int32
	_ = v1933
	var v1938 int64
	_ = v1938
	var v1968 int32
	_ = v1968
	var v1969 int32
	_ = v1969
	var v1970 int64
	_ = v1970
	var v1971 int64
	_ = v1971
	var v1975 int32
	_ = v1975
	var v1985 int64
	_ = v1985
	var v2017 int32
	_ = v2017
	var v2018 int32
	_ = v2018
	var v2021 int32
	_ = v2021
	var v2029 int32
	_ = v2029
	var v2034 int32
	_ = v2034
	var v2041 int32
	_ = v2041
	var v2043 int32
	_ = v2043
	var v2044 int32
	_ = v2044
	var v2047 int32
	_ = v2047
	var v2050 int32
	_ = v2050
	var v2051 int32
	_ = v2051
	var v2052 int32
	_ = v2052
	var v2053 int32
	_ = v2053
	var v2056 int32
	_ = v2056
	var v2063 int32
	_ = v2063
	var v2067 int32
	_ = v2067
	var v2074 int32
	_ = v2074
	var v2075 int32
	_ = v2075
	var v2077 int32
	_ = v2077
	var v2079 int32
	_ = v2079
	var v2080 int32
	_ = v2080
	var v2082 int32
	_ = v2082
	var v2088 float64
	_ = v2088
	var v2089 int64
	_ = v2089
	var v2120 int32
	_ = v2120
	var v2121 int32
	_ = v2121
	var v2124 int32
	_ = v2124
	var v2131 int32
	_ = v2131
	var v2136 int32
	_ = v2136
	var v2142 int32
	_ = v2142
	var v2143 int32
	_ = v2143
	var v2144 int32
	_ = v2144
	var v2147 int32
	_ = v2147
	var v2150 int32
	_ = v2150
	var v2154 int32
	_ = v2154
	var v2158 int32
	_ = v2158
	var v2160 int32
	_ = v2160
	var v2161 int32
	_ = v2161
	var v2163 int32
	_ = v2163
	var v2165 int32
	_ = v2165
	var v2167 int32
	_ = v2167
	var v2169 int32
	_ = v2169
	var v2170 int32
	_ = v2170
	var v2171 int32
	_ = v2171
	var v2176 int32
	_ = v2176
	var v2179 int32
	_ = v2179
	var v2184 int32
	_ = v2184
	var v2185 int64
	_ = v2185
	var v2190 int32
	_ = v2190
	var v2191 int32
	_ = v2191
	var v2197 int32
	_ = v2197
	var v2198 int64
	_ = v2198
	var v2203 int32
	_ = v2203
	var v2204 int32
	_ = v2204
	var v2208 int32
	_ = v2208
	var v2209 int32
	_ = v2209
	var v2210 int64
	_ = v2210
	var v2220 int32
	_ = v2220
	var v2226 int32
	_ = v2226
	var v2230 int32
	_ = v2230
	var v2236 int32
	_ = v2236
	var v2237 int32
	_ = v2237
	var v2238 int32
	_ = v2238
	var v2240 int32
	_ = v2240
	var v2243 int64
	_ = v2243
	var v2245 int64
	_ = v2245
	var v2247 int64
	_ = v2247
	var v2249 int32
	_ = v2249
	var v2250, v2250__h uint64
	_, _ = v2250, v2250__h
	var v2253 int64
	_ = v2253
	var v2256, v2256__h uint64
	_, _ = v2256, v2256__h
	var v2259 int32
	_ = v2259
	var v2262, v2262__h uint64
	_, _ = v2262, v2262__h
	var v2265 int64
	_ = v2265
	var v2268, v2268__h uint64
	_, _ = v2268, v2268__h
	var v2271 int32
	_ = v2271
	var v2273 int32
	_ = v2273
	var v2274 int32
	_ = v2274
	var v2275 int32
	_ = v2275
	var v2278 int32
	_ = v2278
	var v2279 int32
	_ = v2279
	var v2280 int32
	_ = v2280
	var v2281 int32
	_ = v2281
	var v2283 int32
	_ = v2283
	var v2284 int32
	_ = v2284
	var v2286 int32
	_ = v2286
	var v2287 int32
	_ = v2287
	var v2290 int32
	_ = v2290
	var v2291 int32
	_ = v2291
	var v2293 int32
	_ = v2293
	var v2294 int32
	_ = v2294
	var v2295 int32
	_ = v2295
	var v2296 float64
	_ = v2296
	var v2299 int64
	_ = v2299
	var v2301 int32
	_ = v2301
	var v2307 int32
	_ = v2307
	var v2352 int32
	_ = v2352
	var v2353 int64
	_ = v2353
	var v2358 int32
	_ = v2358
	var v2359 int32
	_ = v2359
	var v2362 int32
	_ = v2362
	var v2365 int32
	_ = v2365
	var v2401 int32
	_ = v2401
	var v2402 int32
	_ = v2402
	var v2403 int32
	_ = v2403
	var v2406 int32
	_ = v2406
	var v2407 int32
	_ = v2407
	var v2411 int32
	_ = v2411
	var v2417 int32
	_ = v2417
	var v2419 int32
	_ = v2419
	var v2420 int32
	_ = v2420
	var v2424 int32
	_ = v2424
	var v2426 int32
	_ = v2426
	var v2427 int64
	_ = v2427
	var v2432 int32
	_ = v2432
	var v2433 int32
	_ = v2433
	var v2473 int32
	_ = v2473
	var v2474 int64
	_ = v2474
	var v2479 int32
	_ = v2479
	var v2480 int32
	_ = v2480
	var v2482 int32
	_ = v2482
	var v2484 int32
	_ = v2484
	var v2485 int32
	_ = v2485
	var v2487 int32
	_ = v2487
	var v2488 int32
	_ = v2488
	var v2492 int32
	_ = v2492
	var v2497 int32
	_ = v2497
	var v2503 int32
	_ = v2503
	var v2506 int32
	_ = v2506
	var v2508 int32
	_ = v2508
	var v2510 int32
	_ = v2510
	var v2511 int32
	_ = v2511
	var v2512 int32
	_ = v2512
	var v2513 int32
	_ = v2513
	var v2515 int32
	_ = v2515
	var v2516 int32
	_ = v2516
	var v2517 int64
	_ = v2517
	var v2518 int64
	_ = v2518
	var v2521 int32
	_ = v2521
	var v2522 int32
	_ = v2522
	var v2528 int32
	_ = v2528
	var v2532 int32
	_ = v2532
	var v2534 int32
	_ = v2534
	var v2535 int32
	_ = v2535
	var v2536 int64
	_ = v2536
	var v2540 int32
	_ = v2540
	var v2541 int32
	_ = v2541
	var v2543 int64
	_ = v2543
	var v2550 int32
	_ = v2550
	var v2552 int32
	_ = v2552
	var v2554 int32
	_ = v2554
	var v2555 int32
	_ = v2555
	var v2571 int64
	_ = v2571
	var v2592 int32
	_ = v2592
	var v2593 int32
	_ = v2593
	var v2594 int32
	_ = v2594
	var v2595 int32
	_ = v2595
	var v2596 int32
	_ = v2596
	var v2597 int64
	_ = v2597
	var v2608 int32
	_ = v2608
	var v2609 int32
	_ = v2609
	var v2613 int32
	_ = v2613
	var v2614 int32
	_ = v2614
	var v2615 int64
	_ = v2615
	var v2616 int64
	_ = v2616
	var v2620 int32
	_ = v2620
	var v2625 int32
	_ = v2625
	var v2644 int64
	_ = v2644
	var v2663 int32
	_ = v2663
	var v2664 int32
	_ = v2664
	var v2665 int32
	_ = v2665
	var v2666 int64
	_ = v2666
	var v2668 int32
	_ = v2668
	var v2669 int32
	_ = v2669
	var v2672 int32
	_ = v2672
	var v2674 int32
	_ = v2674
	var v2676 int32
	_ = v2676
	var v2678 int32
	_ = v2678
	var v2684 int32
	_ = v2684
	var v2688 int64
	_ = v2688
	var v2702 int64
	_ = v2702
	var v2718 int32
	_ = v2718
	var v2761 int32
	_ = v2761
	var v2762 int64
	_ = v2762
	var v2767 int32
	_ = v2767
	var v2768 int32
	_ = v2768
	v9 = int64(0)
	v39 = m.G0
	v41 = v39 - int32(384)
	m.G0 = v41
	v43, v43__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(104), v43, v43__h)
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 568, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 252, 4)))
	if v47 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	goto L5
L2:
	;
	goto L3
L3:
	;
	m.G0 = v41 + int32(384)
	return
L4:
	;
	goto L3
L5:
	;
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 368, 4)))
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v50 != 0 {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	v2761 = int32(m.ExcTag)
	v2762 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2767 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(368))
	mBase = m.M
	v2768 = m.ExcPending
	if v2768 != 0 {
		goto L507
	} else {
		goto L508
	}
L8:
	;
	v105 = int32(296)
	v106 = v48 * v105
	v112 = v41 + int32(288)
	v114 = v41 + int32(268)
	v116 = v41 + int32(236)
	v118 = v41 + int32(204)
	v120 = v41 + int32(180)
	v122 = v41 + int32(12)
	v124 = v41 + int32(324)
	v126 = v41 + int32(340)
	v128 = v41 + int32(28)
	v133 = int32(0)
	v146 = v48
	v151 = v9
	v155 = v9
	v157 = v106 - int32(-64)
	v158 = v106 - v105
	goto L28
L9:
	;
	v89 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 364, 1))) = uint8(v89)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 352, 4))) = int32(16764744)
	v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 360, 4))) = v93
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 356, 4))) = v93
	if v93 == v89 {
		goto L8
	} else {
		goto L25
	}
L10:
	;
	v83 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 364, 1))) = uint8(v83)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 356, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 352, 4))) = int32(16764744)
	goto L8
L11:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 36, 4)))
	if v78 == int32(0) {
		goto L9
	} else {
		goto L24
	}
L12:
	;
	if v72 == int32(0) {
		goto L10
	} else {
		goto L23
	}
L13:
	;
	v60 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 380, 1))) = uint8(v60)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 368, 4))) = int32(16259480)
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 376, 4))) = v64
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 372, 4))) = v64
	if v64 == v60 {
		v76 = v50
		goto L11
	} else {
		goto L18
	}
L14:
	;
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 36, 4)))
	if v51 == int32(0) {
		goto L13
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v54 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 380, 1))) = uint8(v54)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 372, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 368, 4))) = int32(16259480)
	v72 = v50
	goto L12
L17:
	;
	goto L16
L18:
	;
	goto L19
L19:
	;
	F__ZN11Json_writer12start_objectEv(m, v64)
	mBase = m.M
	v70 = m.ExcPending
	if v70 != 0 {
		goto L21
	} else {
		goto L22
	}
L20:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	v72 = v71
	goto L12
L21:
	;
	goto L7
L22:
	;
	goto L20
L23:
	;
	v76 = v72
	goto L11
L24:
	;
	goto L10
L25:
	;
	v99 = F__ZN11Json_writer10add_memberEPKc(m, v93, int32(8534450))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L7
	} else {
		goto L26
	}
L26:
	;
	F__ZN11Json_writer11start_arrayEv(m, v93)
	mBase = m.M
	v102 = m.ExcPending
	if v102 != 0 {
		goto L7
	} else {
		goto L27
	}
L27:
	;
	goto L8
L28:
	;
	goto L33
L30:
	;
	v2718 = int32(296)
	v133 = v2684
	v146 = v171
	v151 = v2702
	v155 = v2688 | v155
	v157 = v157 - v2718
	v158 = v158 - v2718
	goto L28
L31:
	;
	v2508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2510 = v2506 * int32(296)
	v2511 = v2508 + v2510
	v2512 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511)), 280, 4)))
	v2513 = v2512 + v2506
	if base.Ui32(v2513) <= base.Ui32(v2506) {
		v2625 = v2508
		v2644 = v151
		goto L488
	} else {
		goto L489
	}
L32:
	;
	v2485 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 156, 4)))
	v2487 = v2485 * int32(296)
	v2488 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2487+v2488)), 272, 4))) = int32(1)
	v2492 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2492+v2487)), 280, 4))) = v146 - v2485
	if v2482 != 0 {
		v2506 = v2485
		goto L31
	} else {
		goto L482
	}
L33:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v167 != v146 {
		goto L40
	} else {
		goto L41
	}
L34:
	;
	v2482 = int32(0)
	v2484 = v2411
	goto L32
L35:
	;
	v2473 = int32(m.ExcTag)
	v2474 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2479 = F__ZN17Json_writer_arrayD2Ev(m, v41+int32(352))
	mBase = m.M
	v2480 = m.ExcPending
	if v2480 != 0 {
		goto L7
	} else {
		goto L481
	}
L36:
	;
	if v1313 == int32(3) {
		goto L253
	} else {
		goto L254
	}
L37:
	;
	v1311 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 272, 4)))
	v1313 = v1311
	v1316 = v1277
	goto L36
L38:
	;
	if v362 != 0 {
		v1277 = v285
		goto L37
	} else {
		goto L247
	}
L39:
	;
	v590 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 248, 4)))
	v591 = int32(296)
	v594 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v169+v590*v591)), 0, 4)))
	v595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v594)), 668, 4)))
	v596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v595)), 108, 4)))
	v597 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 50, 1))) = uint8(v597)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 48, 1))) = uint8(v597)
	v601 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 248, 4)))
	v602 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 4)))
	v603 = v601 - v602
	v605 = v603 + v597
	v607 = v605 * v591
	v609 = v602 * v591
	if v609 != 0 {
		goto L134
	} else {
		goto L135
	}
L40:
	;
	v169 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v171 = v146 - int32(1)
	v173 = v171 * int32(296)
	v174 = v169 + v173
	v175 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 0, 4)))
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v177 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 440, 8)))
	if v177&v151 != int64(0) {
		v2684 = v133
		v2688 = v177
		v2702 = v151
		goto L30
	} else {
		goto L43
	}
L41:
	;
	goto L42
L42:
	;
	v562 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 356, 4)))
	if v562 == int32(0) {
		goto L119
	} else {
		goto L120
	}
L43:
	;
	v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 272, 4)))
	switch v181 {
	case 0:
		v2684 = v133
		v2688 = v177
		v2702 = v151
		goto L30
	default:
		v1313 = v181
		v1316 = v133
		goto L36
	case 4:
		goto L44
	case 5:
		goto L39
	}
L44:
	;
	v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 668, 4)))
	v183 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v182)), 108, 4)))
	v184 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 50, 1))) = uint8(v184)
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 48, 1))) = uint8(v186)
	v188 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	v190 = v188 * int32(296)
	if v190 != 0 {
		goto L45
	} else {
		goto L46
	}
L45:
	;
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 0, 4)))
	base.MemoryCopy(m, v174+v188*int32(-296)+int32(296), v196, v190)
	goto L47
L46:
	;
	goto L47
L47:
	;
	v198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	v201 = v171 - v198 + int32(1)
	if base.Ui32(v201) < base.Ui32(v171) {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v206 = v198 * int32(-296)
	v208 = v157
	v211 = int32(0) - v198
	goto L51
L49:
	;
	v282 = v198
	v285 = v201
	goto L50
L50:
	;
	v320 = v285 * int32(296)
	v321 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v320+v321)), 280, 4))) = v282
	v324 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324+v320)), 272, 4))) = int32(4)
	goto L60
L51:
	;
	v246 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v249 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v249 != v211+v146 {
		goto L53
	} else {
		goto L54
	}
L52:
	;
	v277 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	v282 = v277
	v285 = v171 - v277 + int32(1)
	goto L50
L53:
	;
	v253 = v246 + v206 + v208
	v256 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253-int32(296))), 0, 8)))
	v259 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v253-int32(336))), 0, 8)))
	v261 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v261, v259), v256) != 0 {
		goto L56
	} else {
		goto L57
	}
L54:
	;
	v269 = float64(1)
	goto L55
L55:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v206+v246+v208)), 0, 8))) = v269
	v274 = v211 + int32(1)
	if v274 != int32(-1) {
		v208 = v208 + int32(296)
		v211 = v274
		goto L51
	} else {
		goto L59
	}
L56:
	;
	v265 = base.F64_mul(v256, v259)
	goto L58
L57:
	;
	v265 = v261
	goto L58
L58:
	;
	v269 = v265
	goto L55
L59:
	;
	goto L52
L60:
	;
	v328 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v328 != 0 {
		goto L65
	} else {
		goto L66
	}
L62:
	;
	v553 = int32(m.ExcTag)
	v554 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v559 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(24))
	mBase = m.M
	v560 = m.ExcPending
	if v560 != 0 {
		goto L35
	} else {
		goto L118
	}
L63:
	;
	v363 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v363 != 0 {
		goto L78
	} else {
		goto L79
	}
L64:
	;
	v340 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 1))) = uint8(v340)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = int32(16259480)
	v345 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = v345
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = v345
	if v345 == v340 {
		v361 = v340
		v362 = int32(1)
		goto L63
	} else {
		goto L69
	}
L65:
	;
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v328)), 36, 4)))
	if v329 == int32(0) {
		goto L64
	} else {
		goto L68
	}
L66:
	;
	goto L67
L67:
	;
	v332 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 8, 1))) = uint8(v332)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = int32(16259480)
	v361 = v332
	v362 = int32(1)
	goto L63
L68:
	;
	goto L67
L69:
	;
	goto L70
L70:
	;
	F__ZN11Json_writer12start_objectEv(m, v345)
	mBase = m.M
	v352 = m.ExcPending
	if v352 != 0 {
		goto L72
	} else {
		goto L73
	}
L71:
	;
	v354 = F__ZN11Json_writer10add_memberEPKc(m, v345, int32(8415062))
	mBase = m.M
	v355 = m.ExcPending
	if v355 != 0 {
		goto L62
	} else {
		goto L74
	}
L72:
	;
	goto L35
L73:
	;
	goto L71
L74:
	;
	F__ZN11Json_writer7add_strEPKc(m, v345, int32(8554553))
	mBase = m.M
	v358 = m.ExcPending
	if v358 != 0 {
		goto L62
	} else {
		goto L75
	}
L75:
	;
	v361 = v345
	v362 = int32(0)
	goto L63
L76:
	;
	v392 = v285
	goto L85
L77:
	;
	v374 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 348, 1))) = uint8(v374)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16764744)
	v378 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4))) = v378
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 340, 4))) = v378
	if v378 == v374 {
		v390 = v374
		goto L76
	} else {
		goto L82
	}
L78:
	;
	v364 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v363)), 36, 4)))
	if v364 == int32(0) {
		goto L77
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v367 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 1))) = uint8(v367)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16764744)
	v390 = v367
	goto L76
L81:
	;
	goto L80
L82:
	;
	v385 = F__ZN11Json_writer10add_memberEPKc(m, v378, int32(8534485))
	mBase = m.M
	v386 = m.ExcPending
	if v386 != 0 {
		goto L62
	} else {
		goto L83
	}
L83:
	;
	F__ZN11Json_writer11start_arrayEv(m, v378)
	mBase = m.M
	v388 = m.ExcPending
	if v388 != 0 {
		goto L62
	} else {
		goto L84
	}
L84:
	;
	v390 = v378
	goto L76
L85:
	;
	v429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v183)), 4, 4)))
	if base.Ui32(v429+v285) <= base.Ui32(v392) {
		goto L87
	} else {
		goto L88
	}
L87:
	;
	if v390 == int32(0) {
		goto L38
	} else {
		goto L90
	}
L88:
	;
	goto L89
L89:
	;
	v442 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v442 == int32(0) {
		goto L96
	} else {
		goto L97
	}
L90:
	;
	goto L91
L91:
	;
	F__ZN11Json_writer9end_arrayEv(m, v390)
	mBase = m.M
	v435 = m.ExcPending
	if v435 != 0 {
		goto L93
	} else {
		goto L94
	}
L93:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v441 = m.ExcPending
	if v441 != 0 {
		goto L62
	} else {
		goto L95
	}
L94:
	;
	goto L38
L95:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L96:
	;
	v503 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8)))
	v504 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v508 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v504+v392*int32(296))), 0, 4)))
	v509 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v508)), 0, 4)))
	v510 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v509)), 440, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 8))) = v503 | v510
	v392 = v392 + int32(1)
	goto L85
L97:
	;
	v445 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 36, 4)))
	if v445 != 0 {
		goto L96
	} else {
		goto L98
	}
L98:
	;
	v446 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 332, 1))) = uint8(v446)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16259480)
	v450 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v442)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 328, 4))) = v450
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 324, 4))) = v450
	if v450 == v446 {
		goto L96
	} else {
		goto L99
	}
L99:
	;
	goto L100
L100:
	;
	F__ZN11Json_writer12start_objectEv(m, v450)
	mBase = m.M
	v456 = m.ExcPending
	if v456 != 0 {
		goto L102
	} else {
		goto L103
	}
L101:
	;
	v487 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 324, 4)))
	if v487 == int32(0) {
		goto L96
	} else {
		goto L111
	}
L102:
	;
	v478 = int32(m.ExcTag)
	v479 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v484 = F__ZN17Json_writer_arrayD2Ev(m, v41+int32(336))
	mBase = m.M
	v485 = m.ExcPending
	if v485 != 0 {
		goto L62
	} else {
		goto L110
	}
L103:
	;
	v457 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v461 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v457+v392*int32(296))), 0, 4)))
	goto L104
L104:
	;
	v463 = F__ZN11Json_writer10add_memberEPKc(m, v450, int32(8647212))
	mBase = m.M
	v464 = m.ExcPending
	if v464 != 0 {
		goto L106
	} else {
		goto L107
	}
L105:
	;
	goto L101
L106:
	;
	v468 = int32(m.ExcTag)
	v469 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v474 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(320))
	mBase = m.M
	v475 = m.ExcPending
	if v475 != 0 {
		goto L102
	} else {
		goto L109
	}
L107:
	;
	v465 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 328, 4)))
	F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v465, v461)
	mBase = m.M
	v467 = m.ExcPending
	if v467 != 0 {
		goto L106
	} else {
		goto L108
	}
L108:
	;
	goto L105
L109:
	;
	{
		m.ExcTag = uint32(v468)
		m.ExcVals[0] = uint64(v469)
		m.ExcPending = 1
	}
	goto L102
L110:
	;
	{
		m.ExcTag = uint32(v478)
		m.ExcVals[0] = uint64(v479)
		m.ExcPending = 1
	}
	goto L62
L111:
	;
	v490 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 332, 1))))
	if v490&int32(1) != 0 {
		goto L96
	} else {
		goto L112
	}
L112:
	;
	goto L113
L113:
	;
	F__ZN11Json_writer10end_objectEv(m, v487)
	mBase = m.M
	v494 = m.ExcPending
	if v494 != 0 {
		goto L115
	} else {
		goto L116
	}
L114:
	;
	goto L96
L115:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v500 = m.ExcPending
	if v500 != 0 {
		goto L62
	} else {
		goto L117
	}
L116:
	;
	goto L114
L117:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L118:
	;
	{
		m.ExcTag = uint32(v553)
		m.ExcVals[0] = uint64(v554)
		m.ExcPending = 1
	}
	goto L35
L119:
	;
	v576 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 372, 4)))
	if v576 == int32(0) {
		goto L4
	} else {
		goto L127
	}
L120:
	;
	v565 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 364, 1))))
	if v565&int32(1) != 0 {
		goto L119
	} else {
		goto L121
	}
L121:
	;
	goto L122
L122:
	;
	F__ZN11Json_writer9end_arrayEv(m, v562)
	mBase = m.M
	v569 = m.ExcPending
	if v569 != 0 {
		goto L124
	} else {
		goto L125
	}
L123:
	;
	goto L119
L124:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v575 = m.ExcPending
	if v575 != 0 {
		goto L35
	} else {
		goto L126
	}
L125:
	;
	goto L123
L126:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L127:
	;
	v579 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 380, 1))))
	if v579&int32(1) != 0 {
		goto L4
	} else {
		goto L128
	}
L128:
	;
	goto L129
L129:
	;
	F__ZN11Json_writer10end_objectEv(m, v576)
	mBase = m.M
	v583 = m.ExcPending
	if v583 != 0 {
		goto L131
	} else {
		goto L132
	}
L131:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v589 = m.ExcPending
	if v589 != 0 {
		goto L35
	} else {
		goto L133
	}
L132:
	;
	goto L4
L133:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L134:
	;
	v610 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v612 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 0, 4)))
	base.MemoryCopy(m, v610+v607, v612, v609)
	goto L136
L135:
	;
	goto L136
L136:
	;
	v614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 4)))
	if base.Ui32(v605) < base.Ui32(v614+v605) {
		goto L137
	} else {
		goto L138
	}
L137:
	;
	v623 = v601*int32(296) - v609 + int32(360)
	v625 = v605
	v628 = v614
	goto L140
L138:
	;
	goto L139
L139:
	;
	v727 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v727+v607)), 272, 4))) = int32(5)
	v731 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v733 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v731+v607)), 280, 4))) = v733
	v736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v736 != v605 {
		goto L149
	} else {
		goto L150
	}
L140:
	;
	v661 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v663 != v625 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	goto L139
L142:
	;
	v665 = v623 + v661
	v668 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665-int32(296))), 0, 8)))
	v671 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v665-int32(336))), 0, 8)))
	v673 = float64(1.7976931348623153e+308)
	if base.F64_gt(base.F64_div(v673, v671), v668) != 0 {
		goto L145
	} else {
		goto L146
	}
L143:
	;
	v681 = float64(1)
	goto L144
L144:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v661+v623)), 0, 8))) = v681
	v685 = int32(1)
	v688 = v628 - v685
	if v688 != 0 {
		v623 = v623 + int32(296)
		v625 = v625 + v685
		v628 = v688
		goto L140
	} else {
		goto L148
	}
L145:
	;
	v677 = base.F64_mul(v668, v671)
	goto L147
L146:
	;
	v677 = v673
	goto L147
L147:
	;
	v681 = v677
	goto L144
L148:
	;
	goto L141
L149:
	;
	v738 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v742 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v738+v603*int32(296))), 64, 8)))
	v743 = v742
	goto L151
L150:
	;
	v743 = float64(1)
	goto L151
L151:
	;
	v744 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 16, 8)))
	if v733+v603 != v171 {
		goto L152
	} else {
		goto L153
	}
L152:
	;
	v747 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v754 = v747 + v158
	v756 = v733 + v601 - v602 + int32(1)
	v761 = v155
	goto L155
L153:
	;
	v808 = v155
	goto L154
L154:
	;
	if base.Ui32(v605) < base.Ui32(v605+v733) {
		goto L158
	} else {
		goto L159
	}
L155:
	;
	v791 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v754)), 0, 4)))
	v792 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v791)), 0, 4)))
	v793 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v792)), 440, 8)))
	v794 = v793 | v761
	v798 = v756 + int32(1)
	if v146 != v798 {
		v754 = v754 - int32(296)
		v756 = v798
		v761 = v794
		goto L155
	} else {
		goto L157
	}
L156:
	;
	v808 = v794
	goto L154
L157:
	;
	goto L156
L158:
	;
	v840 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v841 = int32(296)
	v847 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8)))
	v849 = v840 + (v601*v841 - v609) + v841
	v851 = v605
	v869 = v847
	goto L161
L159:
	;
	goto L160
L160:
	;
	v937 = v41 + int32(24)
	v938, v938__h = 0x0, 0x0
	v939 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 160, 8))) = v939
	v941 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 112, 4))) = v941
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 96, 4))) = v941
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 80, 4))) = v941
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 64, 8))) = v939
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 0, 4))) = v941
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 8, 8))) = v939
	base.Simd_p_v128_store(m, v937, int32(16), v938, v938__h)
	base.Simd_p_v128_store(m, v937, int32(40), v938, v938__h)
	base.Simd_p_v128_store(m, v937, int32(120), v938, v938__h)
	base.Simd_p_v128_store(m, v937, int32(136), v938, v938__h)
	base.Simd_p_v128_store(m, v937, int32(272), v938, v938__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 288, 2))) = uint16(v941)
	v966 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 156, 4))) = v966
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 180, 4))) = v966
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 200, 1))) = uint8(v941)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 212, 4))) = v966
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 232, 1))) = uint8(v941)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 256, 8))) = v939
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 168, 2))) = uint16(v941)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 240, 4))) = int32(16945680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 208, 4))) = int32(16945936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 176, 4))) = int32(16945868)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 152, 4))) = int32(16945792)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 244, 1))) = uint8(v941)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v937)), 248, 4))) = v941
	goto L164
L161:
	;
	v886 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v849)), 0, 4)))
	v887 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v886)), 0, 4)))
	v888 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v887)), 440, 8)))
	v889 = v869 | v888
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 112, 8))) = v889
	v894 = v851 + int32(1)
	v895 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 4)))
	if base.Ui32(v894) < base.Ui32(v895+v605) {
		v849 = v849 + int32(296)
		v851 = v894
		v869 = v889
		goto L161
	} else {
		goto L163
	}
L162:
	;
	goto L160
L163:
	;
	goto L162
L164:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = int64(0)
	goto L165
L165:
	;
	v994 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v994 != 0 {
		goto L170
	} else {
		goto L171
	}
L167:
	;
	v1256 = int32(m.ExcTag)
	v1257 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1262 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(336))
	mBase = m.M
	v1263 = m.ExcPending
	if v1263 != 0 {
		goto L35
	} else {
		goto L246
	}
L168:
	;
	v1029 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v1029 != 0 {
		goto L183
	} else {
		goto L184
	}
L169:
	;
	v1006 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 348, 1))) = uint8(v1006)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16259480)
	v1011 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4))) = v1011
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 340, 4))) = v1011
	if v1011 == v1006 {
		v1027 = v1006
		v1028 = int32(1)
		goto L168
	} else {
		goto L174
	}
L170:
	;
	v995 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v994)), 36, 4)))
	if v995 == int32(0) {
		goto L169
	} else {
		goto L173
	}
L171:
	;
	goto L172
L172:
	;
	v998 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 1))) = uint8(v998)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16259480)
	v1027 = v998
	v1028 = int32(1)
	goto L168
L173:
	;
	goto L172
L174:
	;
	goto L175
L175:
	;
	F__ZN11Json_writer12start_objectEv(m, v1011)
	mBase = m.M
	v1018 = m.ExcPending
	if v1018 != 0 {
		goto L177
	} else {
		goto L178
	}
L176:
	;
	v1020 = F__ZN11Json_writer10add_memberEPKc(m, v1011, int32(8415062))
	mBase = m.M
	v1021 = m.ExcPending
	if v1021 != 0 {
		goto L167
	} else {
		goto L179
	}
L177:
	;
	goto L35
L178:
	;
	goto L176
L179:
	;
	F__ZN11Json_writer7add_strEPKc(m, v1011, int32(8570485))
	mBase = m.M
	v1024 = m.ExcPending
	if v1024 != 0 {
		goto L167
	} else {
		goto L180
	}
L180:
	;
	v1027 = v1011
	v1028 = int32(0)
	goto L168
L181:
	;
	v1058 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v596)), 4, 4)))
	v1061 = v1058 + v605
	v1067 = base.F64_mul(v743, v744)
	v1068 = v808
	goto L190
L182:
	;
	v1040 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 332, 1))) = uint8(v1040)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16764744)
	v1044 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 328, 4))) = v1044
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 324, 4))) = v1044
	if v1044 == v1040 {
		v1056 = v1040
		goto L181
	} else {
		goto L187
	}
L183:
	;
	v1030 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1029)), 36, 4)))
	if v1030 == int32(0) {
		goto L182
	} else {
		goto L186
	}
L184:
	;
	goto L185
L185:
	;
	v1033 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 1))) = uint8(v1033)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16764744)
	v1056 = v1033
	goto L181
L186:
	;
	goto L185
L187:
	;
	v1051 = F__ZN11Json_writer10add_memberEPKc(m, v1044, int32(8534485))
	mBase = m.M
	v1052 = m.ExcPending
	if v1052 != 0 {
		goto L167
	} else {
		goto L188
	}
L188:
	;
	F__ZN11Json_writer11start_arrayEv(m, v1044)
	mBase = m.M
	v1054 = m.ExcPending
	if v1054 != 0 {
		goto L167
	} else {
		goto L189
	}
L189:
	;
	v1056 = v1044
	goto L181
L190:
	;
	if base.Ui32(v1061) <= base.Ui32(v171) {
		goto L193
	} else {
		goto L194
	}
L192:
	;
	v1196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1197 = v1196 + v1148
	v1198 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 0, 4)))
	v1199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1198)), 0, 4)))
	v1200 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1197)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v1203 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1199)), 440, 8)))
	if v1144 != 0 {
		goto L238
	} else {
		goto L239
	}
L193:
	;
	goto L196
L194:
	;
	goto L195
L195:
	;
	if v1056 != 0 {
		goto L224
	} else {
		goto L225
	}
L196:
	;
	goto L199
L198:
	;
	v1171 = int32(m.ExcTag)
	v1172 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1177 = F__ZN17Json_writer_arrayD2Ev(m, v41+int32(320))
	mBase = m.M
	v1178 = m.ExcPending
	if v1178 != 0 {
		goto L167
	} else {
		goto L223
	}
L199:
	;
	v1099 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v1099 != 0 {
		goto L205
	} else {
		goto L206
	}
L201:
	;
	v1158 = int32(m.ExcTag)
	v1159 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1164 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(8))
	mBase = m.M
	v1165 = m.ExcPending
	if v1165 != 0 {
		goto L198
	} else {
		goto L222
	}
L202:
	;
	v1146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1148 = v1061 * int32(296)
	v1149 = v1146 + v1148
	v1150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1149)), 0, 4)))
	F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m, l0, v1150, v1068, v1146, v1061, int32(0), v1067, v1149, v937)
	mBase = m.M
	v1153 = m.ExcPending
	if v1153 != 0 {
		goto L201
	} else {
		goto L221
	}
L203:
	;
	if v1123 == int32(0) {
		v1144 = v1126
		goto L202
	} else {
		goto L214
	}
L204:
	;
	v1110 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 1))) = uint8(v1110)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v1115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v1115
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v1115
	if v1115 == v1110 {
		v1144 = v1110
		goto L202
	} else {
		goto L209
	}
L205:
	;
	v1100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1099)), 36, 4)))
	if v1100 == int32(0) {
		goto L204
	} else {
		goto L208
	}
L206:
	;
	goto L207
L207:
	;
	v1103 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 1))) = uint8(v1103)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v1123 = v1099
	v1126 = v1103
	goto L203
L208:
	;
	goto L207
L209:
	;
	goto L210
L210:
	;
	F__ZN11Json_writer12start_objectEv(m, v1115)
	mBase = m.M
	v1121 = m.ExcPending
	if v1121 != 0 {
		goto L212
	} else {
		goto L213
	}
L211:
	;
	v1122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	v1123 = v1122
	v1126 = v1115
	goto L203
L212:
	;
	goto L198
L213:
	;
	goto L211
L214:
	;
	v1129 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1123)), 36, 4)))
	if v1129 != 0 {
		v1144 = v1126
		goto L202
	} else {
		goto L215
	}
L215:
	;
	if v1126 == int32(0) {
		goto L216
	} else {
		goto L217
	}
L216:
	;
	v1144 = int32(0)
	goto L202
L217:
	;
	goto L218
L218:
	;
	v1133 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1137 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1133+v1061*int32(296))), 0, 4)))
	v1139 = F__ZN11Json_writer10add_memberEPKc(m, v1126, int32(8647212))
	mBase = m.M
	v1140 = m.ExcPending
	if v1140 != 0 {
		goto L201
	} else {
		goto L219
	}
L219:
	;
	F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v1126, v1137)
	mBase = m.M
	v1142 = m.ExcPending
	if v1142 != 0 {
		goto L201
	} else {
		goto L220
	}
L220:
	;
	v1144 = v1126
	goto L202
L221:
	;
	goto L192
L222:
	;
	{
		m.ExcTag = uint32(v1158)
		m.ExcVals[0] = uint64(v1159)
		m.ExcPending = 1
	}
	goto L198
L223:
	;
	{
		m.ExcTag = uint32(v1171)
		m.ExcVals[0] = uint64(v1172)
		m.ExcPending = 1
	}
	goto L167
L224:
	;
	goto L227
L225:
	;
	goto L226
L226:
	;
	if v1028 != 0 {
		v1277 = v605
		goto L37
	} else {
		goto L232
	}
L227:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1056)
	mBase = m.M
	v1181 = m.ExcPending
	if v1181 != 0 {
		goto L229
	} else {
		goto L230
	}
L228:
	;
	goto L226
L229:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1187 = m.ExcPending
	if v1187 != 0 {
		goto L167
	} else {
		goto L231
	}
L230:
	;
	goto L228
L231:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L232:
	;
	goto L233
L233:
	;
	F__ZN11Json_writer10end_objectEv(m, v1027)
	mBase = m.M
	v1189 = m.ExcPending
	if v1189 != 0 {
		goto L235
	} else {
		goto L236
	}
L235:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1195 = m.ExcPending
	if v1195 != 0 {
		goto L167
	} else {
		goto L237
	}
L236:
	;
	v1277 = v605
	goto L37
L237:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L238:
	;
	goto L241
L239:
	;
	goto L240
L240:
	;
	v1061 = v1061 + int32(1)
	v1067 = base.F64_mul(v1067, v1200)
	v1068 = v1068 & (v1203 ^ int64(-1))
	goto L190
L241:
	;
	F__ZN11Json_writer10end_objectEv(m, v1144)
	mBase = m.M
	v1205 = m.ExcPending
	if v1205 != 0 {
		goto L243
	} else {
		goto L244
	}
L242:
	;
	goto L240
L243:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1211 = m.ExcPending
	if v1211 != 0 {
		goto L167
	} else {
		goto L245
	}
L244:
	;
	goto L242
L245:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L246:
	;
	{
		m.ExcTag = uint32(v1256)
		m.ExcVals[0] = uint64(v1257)
		m.ExcPending = 1
	}
	goto L35
L247:
	;
	goto L248
L248:
	;
	F__ZN11Json_writer10end_objectEv(m, v361)
	mBase = m.M
	v1266 = m.ExcPending
	if v1266 != 0 {
		goto L250
	} else {
		goto L251
	}
L249:
	;
	v1277 = v285
	goto L37
L250:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1272 = m.ExcPending
	if v1272 != 0 {
		goto L35
	} else {
		goto L252
	}
L251:
	;
	goto L249
L252:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L253:
	;
	v1352 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 180, 4)))
	v1354 = v1352 * int32(296)
	v1355 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1354+v1355)), 272, 4))) = int32(3)
	v1359 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1359+v1354)), 280, 4))) = v146 - v1352
	v1364 = v41 + int32(24)
	v1365, v1365__h = 0x0, 0x0
	v1366 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 160, 8))) = v1366
	v1368 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 112, 4))) = v1368
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 96, 4))) = v1368
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 80, 4))) = v1368
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 64, 8))) = v1366
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 0, 4))) = v1368
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 8, 8))) = v1366
	base.Simd_p_v128_store(m, v1364, int32(16), v1365, v1365__h)
	base.Simd_p_v128_store(m, v1364, int32(40), v1365, v1365__h)
	base.Simd_p_v128_store(m, v1364, int32(120), v1365, v1365__h)
	base.Simd_p_v128_store(m, v1364, int32(136), v1365, v1365__h)
	base.Simd_p_v128_store(m, v1364, int32(272), v1365, v1365__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 288, 2))) = uint16(v1368)
	v1393 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 156, 4))) = v1393
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 180, 4))) = v1393
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 200, 1))) = uint8(v1368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 212, 4))) = v1393
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 232, 1))) = uint8(v1368)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 256, 8))) = v1366
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 168, 2))) = uint16(v1368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 240, 4))) = int32(16945680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 208, 4))) = int32(16945936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 176, 4))) = int32(16945868)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 152, 4))) = int32(16945792)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 244, 1))) = uint8(v1368)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1364)), 248, 4))) = v1368
	goto L256
L254:
	;
	v1819 = v1313
	v1822 = v1316
	goto L255
L255:
	;
	if v1819 == int32(2) {
		goto L361
	} else {
		goto L362
	}
L256:
	;
	v1420 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v1420 != v1352 {
		goto L257
	} else {
		goto L258
	}
L257:
	;
	v1422 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1426 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1422+v1354-int32(232))), 0, 8)))
	v1427 = v1426
	goto L259
L258:
	;
	v1427 = float64(1)
	goto L259
L259:
	;
	if base.Ui32(v1352) <= base.Ui32(v171) {
		goto L260
	} else {
		goto L261
	}
L260:
	;
	v1429 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1432 = v1429 + v1354
	v1434 = v1352
	v1439 = v155
	goto L263
L261:
	;
	v1486 = v155
	goto L262
L262:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = int64(0)
	goto L267
L263:
	;
	v1469 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1432)), 0, 4)))
	v1470 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1469)), 0, 4)))
	v1471 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1470)), 440, 8)))
	v1472 = v1471 | v1439
	v1476 = v1434 + int32(1)
	if base.Ui32(v1476) <= base.Ui32(v171) {
		v1432 = v1432 + int32(296)
		v1434 = v1476
		v1439 = v1472
		goto L263
	} else {
		goto L265
	}
L264:
	;
	v1486 = v1472
	goto L262
L265:
	;
	goto L264
L266:
	;
	v1819 = v1735
	v1822 = v1352
	goto L255
L267:
	;
	v1518 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v1518 != 0 {
		goto L272
	} else {
		goto L273
	}
L269:
	;
	v1809 = int32(m.ExcTag)
	v1810 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1815 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(336))
	mBase = m.M
	v1816 = m.ExcPending
	if v1816 != 0 {
		goto L35
	} else {
		goto L360
	}
L270:
	;
	v1553 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v1553 != 0 {
		goto L285
	} else {
		goto L286
	}
L271:
	;
	v1530 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 348, 1))) = uint8(v1530)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16259480)
	v1535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1518)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4))) = v1535
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 340, 4))) = v1535
	if v1535 == v1530 {
		v1551 = v1530
		v1552 = int32(1)
		goto L270
	} else {
		goto L276
	}
L272:
	;
	v1519 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1518)), 36, 4)))
	if v1519 == int32(0) {
		goto L271
	} else {
		goto L275
	}
L273:
	;
	goto L274
L274:
	;
	v1522 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 1))) = uint8(v1522)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16259480)
	v1551 = v1522
	v1552 = int32(1)
	goto L270
L275:
	;
	goto L274
L276:
	;
	goto L277
L277:
	;
	F__ZN11Json_writer12start_objectEv(m, v1535)
	mBase = m.M
	v1542 = m.ExcPending
	if v1542 != 0 {
		goto L279
	} else {
		goto L280
	}
L278:
	;
	v1544 = F__ZN11Json_writer10add_memberEPKc(m, v1535, int32(8415062))
	mBase = m.M
	v1545 = m.ExcPending
	if v1545 != 0 {
		goto L269
	} else {
		goto L281
	}
L279:
	;
	goto L35
L280:
	;
	goto L278
L281:
	;
	F__ZN11Json_writer7add_strEPKc(m, v1535, int32(8594166))
	mBase = m.M
	v1548 = m.ExcPending
	if v1548 != 0 {
		goto L269
	} else {
		goto L282
	}
L282:
	;
	v1551 = v1535
	v1552 = int32(0)
	goto L270
L283:
	;
	v1583 = v1352
	v1589 = float64(1)
	v1590 = v1486
	v1609 = v1427
	goto L292
L284:
	;
	v1564 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 332, 1))) = uint8(v1564)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16764744)
	v1568 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 328, 4))) = v1568
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 324, 4))) = v1568
	if v1568 == v1564 {
		v1580 = v1564
		goto L283
	} else {
		goto L289
	}
L285:
	;
	v1554 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1553)), 36, 4)))
	if v1554 == int32(0) {
		goto L284
	} else {
		goto L288
	}
L286:
	;
	goto L287
L287:
	;
	v1557 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 1))) = uint8(v1557)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16764744)
	v1580 = v1557
	goto L283
L288:
	;
	goto L287
L289:
	;
	v1575 = F__ZN11Json_writer10add_memberEPKc(m, v1568, int32(8534485))
	mBase = m.M
	v1576 = m.ExcPending
	if v1576 != 0 {
		goto L269
	} else {
		goto L290
	}
L290:
	;
	F__ZN11Json_writer11start_arrayEv(m, v1568)
	mBase = m.M
	v1578 = m.ExcPending
	if v1578 != 0 {
		goto L269
	} else {
		goto L291
	}
L291:
	;
	v1580 = v1568
	goto L283
L292:
	;
	if base.Ui32(v1583) <= base.Ui32(v171) {
		goto L296
	} else {
		goto L297
	}
L294:
	;
	v1747 = v1744 + v1670
	v1748 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 0, 4)))
	v1749 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 0, 4)))
	v1750 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1747)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v1753 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1748)), 668, 4)))
	v1754 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1749)), 440, 8)))
	if v1666 != 0 {
		goto L349
	} else {
		goto L350
	}
L295:
	;
	v1736 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1737 = v1736 + v1670
	v1738 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1737)), 24, 8)))
	if base.F64_gt(v1738, v1676) == int32(0) {
		v1744 = v1736
		goto L294
	} else {
		goto L348
	}
L296:
	;
	goto L299
L297:
	;
	goto L298
L298:
	;
	if base.F64_gt(v1589, float64(1)) != 0 {
		goto L329
	} else {
		goto L330
	}
L299:
	;
	goto L302
L301:
	;
	v1700 = int32(m.ExcTag)
	v1701 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1706 = F__ZN17Json_writer_arrayD2Ev(m, v41+int32(320))
	mBase = m.M
	v1707 = m.ExcPending
	if v1707 != 0 {
		goto L269
	} else {
		goto L328
	}
L302:
	;
	v1621 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v1621 != 0 {
		goto L308
	} else {
		goto L309
	}
L304:
	;
	v1686 = int32(m.ExcTag)
	v1687 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v1692 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(8))
	mBase = m.M
	v1693 = m.ExcPending
	if v1693 != 0 {
		goto L301
	} else {
		goto L327
	}
L305:
	;
	v1668 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1670 = v1583 * int32(296)
	v1671 = v1668 + v1670
	v1672 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 288, 1))))
	if v1672 != int32(1) {
		v1744 = v1668
		goto L294
	} else {
		goto L324
	}
L306:
	;
	if v1645 == int32(0) {
		v1666 = v1648
		goto L305
	} else {
		goto L317
	}
L307:
	;
	v1632 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 1))) = uint8(v1632)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v1637 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v1637
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v1637
	if v1637 == v1632 {
		v1666 = v1632
		goto L305
	} else {
		goto L312
	}
L308:
	;
	v1622 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1621)), 36, 4)))
	if v1622 == int32(0) {
		goto L307
	} else {
		goto L311
	}
L309:
	;
	goto L310
L310:
	;
	v1625 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 1))) = uint8(v1625)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v1645 = v1621
	v1648 = v1625
	goto L306
L311:
	;
	goto L310
L312:
	;
	goto L313
L313:
	;
	F__ZN11Json_writer12start_objectEv(m, v1637)
	mBase = m.M
	v1643 = m.ExcPending
	if v1643 != 0 {
		goto L315
	} else {
		goto L316
	}
L314:
	;
	v1644 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	v1645 = v1644
	v1648 = v1637
	goto L306
L315:
	;
	goto L301
L316:
	;
	goto L314
L317:
	;
	v1651 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1645)), 36, 4)))
	if v1651 != 0 {
		v1666 = v1648
		goto L305
	} else {
		goto L318
	}
L318:
	;
	if v1648 == int32(0) {
		goto L319
	} else {
		goto L320
	}
L319:
	;
	v1666 = int32(0)
	goto L305
L320:
	;
	goto L321
L321:
	;
	v1655 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1659 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1655+v1583*int32(296))), 0, 4)))
	v1661 = F__ZN11Json_writer10add_memberEPKc(m, v1648, int32(8647212))
	mBase = m.M
	v1662 = m.ExcPending
	if v1662 != 0 {
		goto L304
	} else {
		goto L322
	}
L322:
	;
	F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v1648, v1659)
	mBase = m.M
	v1664 = m.ExcPending
	if v1664 != 0 {
		goto L304
	} else {
		goto L323
	}
L323:
	;
	v1666 = v1648
	goto L305
L324:
	;
	v1675 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 289, 1))))
	if v1675 != 0 {
		v1744 = v1668
		goto L294
	} else {
		goto L325
	}
L325:
	;
	v1676 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 24, 8)))
	v1677 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1671)), 0, 4)))
	F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m, l0, v1677, v1590, v1668, v1583, int32(1), v1609, v1671, v1364)
	mBase = m.M
	v1680 = m.ExcPending
	if v1680 != 0 {
		goto L304
	} else {
		goto L326
	}
L326:
	;
	goto L295
L327:
	;
	{
		m.ExcTag = uint32(v1686)
		m.ExcVals[0] = uint64(v1687)
		m.ExcPending = 1
	}
	goto L301
L328:
	;
	{
		m.ExcTag = uint32(v1700)
		m.ExcVals[0] = uint64(v1701)
		m.ExcPending = 1
	}
	goto L269
L329:
	;
	v1711 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1712 = v1711 + v173
	v1713 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 24, 8)))
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1712)), 24, 8))) = base.F64_div(v1713, v1589)
	goto L331
L330:
	;
	goto L331
L331:
	;
	if v1580 != 0 {
		goto L332
	} else {
		goto L333
	}
L332:
	;
	goto L335
L333:
	;
	goto L334
L334:
	;
	if v1552 == int32(0) {
		goto L340
	} else {
		goto L341
	}
L335:
	;
	F__ZN11Json_writer9end_arrayEv(m, v1580)
	mBase = m.M
	v1718 = m.ExcPending
	if v1718 != 0 {
		goto L337
	} else {
		goto L338
	}
L336:
	;
	goto L334
L337:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1724 = m.ExcPending
	if v1724 != 0 {
		goto L269
	} else {
		goto L339
	}
L338:
	;
	goto L336
L339:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L340:
	;
	goto L343
L341:
	;
	goto L342
L342:
	;
	v1735 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 272, 4)))
	goto L266
L343:
	;
	F__ZN11Json_writer10end_objectEv(m, v1551)
	mBase = m.M
	v1728 = m.ExcPending
	if v1728 != 0 {
		goto L345
	} else {
		goto L346
	}
L344:
	;
	goto L342
L345:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1734 = m.ExcPending
	if v1734 != 0 {
		goto L269
	} else {
		goto L347
	}
L346:
	;
	goto L344
L347:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L348:
	;
	*(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1737)), 24, 8))) = v1676
	v1743 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1744 = v1743
	goto L294
L349:
	;
	goto L352
L350:
	;
	goto L351
L351:
	;
	if v1753 != 0 {
		goto L357
	} else {
		goto L358
	}
L352:
	;
	F__ZN11Json_writer10end_objectEv(m, v1666)
	mBase = m.M
	v1756 = m.ExcPending
	if v1756 != 0 {
		goto L354
	} else {
		goto L355
	}
L353:
	;
	goto L351
L354:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v1762 = m.ExcPending
	if v1762 != 0 {
		goto L269
	} else {
		goto L356
	}
L355:
	;
	goto L353
L356:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L357:
	;
	v1764 = base.F64_mul(v1589, v1750)
	goto L359
L358:
	;
	v1764 = v1589
	goto L359
L359:
	;
	v1583 = v1583 + int32(1)
	v1589 = v1764
	v1590 = v1590 & (v1754 ^ int64(-1))
	v1609 = base.F64_mul(v1609, v1750)
	goto L292
L360:
	;
	{
		m.ExcTag = uint32(v1809)
		m.ExcVals[0] = uint64(v1810)
		m.ExcPending = 1
	}
	goto L35
L361:
	;
	v1858 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 212, 4)))
	v1859 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1861 = v41 + int32(24)
	v1862, v1862__h = 0x0, 0x0
	v1863 = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 160, 8))) = v1863
	v1865 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 112, 4))) = v1865
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 96, 4))) = v1865
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 80, 4))) = v1865
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 64, 8))) = v1863
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 0, 4))) = v1865
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 8, 8))) = v1863
	base.Simd_p_v128_store(m, v1861, int32(16), v1862, v1862__h)
	base.Simd_p_v128_store(m, v1861, int32(40), v1862, v1862__h)
	base.Simd_p_v128_store(m, v1861, int32(120), v1862, v1862__h)
	base.Simd_p_v128_store(m, v1861, int32(136), v1862, v1862__h)
	base.Simd_p_v128_store(m, v1861, int32(272), v1862, v1862__h)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 288, 2))) = uint16(v1865)
	v1890 = int32(61)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 156, 4))) = v1890
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 180, 4))) = v1890
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 200, 1))) = uint8(v1865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 212, 4))) = v1890
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 232, 1))) = uint8(v1865)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 256, 8))) = v1863
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 168, 2))) = uint16(v1865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 240, 4))) = int32(16945680)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 208, 4))) = int32(16945936)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 176, 4))) = int32(16945868)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 152, 4))) = int32(16945792)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 244, 1))) = uint8(v1865)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1861)), 248, 4))) = v1865
	goto L364
L362:
	;
	v2362 = v1819
	v2365 = v1822
	goto L363
L363:
	;
	if v2362 != int32(1) {
		v2506 = v2365
		goto L31
	} else {
		goto L470
	}
L364:
	;
	v1917 = v1858 * int32(296)
	v1919 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 56, 4)))
	if v1919 != v1858 {
		goto L365
	} else {
		goto L366
	}
L365:
	;
	v1921 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1925 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1921+v1917-int32(232))), 0, 8)))
	v1926 = v1925
	goto L367
L366:
	;
	v1926 = float64(1)
	goto L367
L367:
	;
	if base.Ui32(v1858) <= base.Ui32(v171) {
		goto L368
	} else {
		goto L369
	}
L368:
	;
	v1928 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v1931 = v1928 + v1917
	v1933 = v1858
	v1938 = v155
	goto L371
L369:
	;
	v1985 = v155
	goto L370
L370:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 8))) = int64(0)
	goto L375
L371:
	;
	v1968 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1931)), 0, 4)))
	v1969 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1968)), 0, 4)))
	v1970 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v1969)), 440, 8)))
	v1971 = v1970 | v1938
	v1975 = v1933 + int32(1)
	if base.Ui32(v1975) <= base.Ui32(v171) {
		v1931 = v1931 + int32(296)
		v1933 = v1975
		v1938 = v1971
		goto L371
	} else {
		goto L373
	}
L372:
	;
	v1985 = v1971
	goto L370
L373:
	;
	goto L372
L374:
	;
	v2362 = v2237
	v2365 = v1858
	goto L363
L375:
	;
	v2017 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v2017 != 0 {
		goto L380
	} else {
		goto L381
	}
L377:
	;
	v2352 = int32(m.ExcTag)
	v2353 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2358 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(336))
	mBase = m.M
	v2359 = m.ExcPending
	if v2359 != 0 {
		goto L35
	} else {
		goto L469
	}
L378:
	;
	v2052 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v2052 != 0 {
		goto L393
	} else {
		goto L394
	}
L379:
	;
	v2029 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 348, 1))) = uint8(v2029)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16259480)
	v2034 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 344, 4))) = v2034
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 340, 4))) = v2034
	if v2034 == v2029 {
		v2050 = v2029
		v2051 = int32(1)
		goto L378
	} else {
		goto L384
	}
L380:
	;
	v2018 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2017)), 36, 4)))
	if v2018 == int32(0) {
		goto L379
	} else {
		goto L383
	}
L381:
	;
	goto L382
L382:
	;
	v2021 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 1))) = uint8(v2021)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 336, 4))) = int32(16259480)
	v2050 = v2021
	v2051 = int32(1)
	goto L378
L383:
	;
	goto L382
L384:
	;
	goto L385
L385:
	;
	F__ZN11Json_writer12start_objectEv(m, v2034)
	mBase = m.M
	v2041 = m.ExcPending
	if v2041 != 0 {
		goto L387
	} else {
		goto L388
	}
L386:
	;
	v2043 = F__ZN11Json_writer10add_memberEPKc(m, v2034, int32(8415062))
	mBase = m.M
	v2044 = m.ExcPending
	if v2044 != 0 {
		goto L377
	} else {
		goto L389
	}
L387:
	;
	goto L35
L388:
	;
	goto L386
L389:
	;
	F__ZN11Json_writer7add_strEPKc(m, v2034, int32(8570475))
	mBase = m.M
	v2047 = m.ExcPending
	if v2047 != 0 {
		goto L377
	} else {
		goto L390
	}
L390:
	;
	v2050 = v2034
	v2051 = int32(0)
	goto L378
L391:
	;
	v2080 = v1859 + v1917
	v2082 = v1858
	v2088 = v1926
	v2089 = v1985
	goto L400
L392:
	;
	v2063 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 332, 1))) = uint8(v2063)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16764744)
	v2067 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 328, 4))) = v2067
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 324, 4))) = v2067
	if v2067 == v2063 {
		v2079 = v2063
		goto L391
	} else {
		goto L397
	}
L393:
	;
	v2053 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2052)), 36, 4)))
	if v2053 == int32(0) {
		goto L392
	} else {
		goto L396
	}
L394:
	;
	goto L395
L395:
	;
	v2056 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 1))) = uint8(v2056)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 320, 4))) = int32(16764744)
	v2079 = v2056
	goto L391
L396:
	;
	goto L395
L397:
	;
	v2074 = F__ZN11Json_writer10add_memberEPKc(m, v2067, int32(8534485))
	mBase = m.M
	v2075 = m.ExcPending
	if v2075 != 0 {
		goto L377
	} else {
		goto L398
	}
L398:
	;
	F__ZN11Json_writer11start_arrayEv(m, v2067)
	mBase = m.M
	v2077 = m.ExcPending
	if v2077 != 0 {
		goto L377
	} else {
		goto L399
	}
L399:
	;
	v2079 = v2067
	goto L391
L400:
	;
	if base.Ui32(v2082) <= base.Ui32(v171) {
		goto L404
	} else {
		goto L405
	}
L402:
	;
	v2293 = v2291 + v2169
	v2294 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293)), 0, 4)))
	v2295 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2294)), 0, 4)))
	v2296 = *(*float64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2293)), 24, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v2299 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2295)), 440, 8)))
	if v2165 != 0 {
		goto L461
	} else {
		goto L462
	}
L403:
	;
	v2238 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	if v2082 != v1858 {
		v2291 = v2238
		goto L402
	} else {
		goto L452
	}
L404:
	;
	goto L407
L405:
	;
	goto L406
L406:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 272, 4))) = int32(2)
	v2208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 0, 4)))
	v2209 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2208)), 668, 4)))
	v2210 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2209)), 72, 8)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2080)), 280, 4))) = base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v2210)>>(uint(int64(32))%64)))) + base.I32_popcnt(base.I32_wrap_i64(v2210))
	if v2079 != 0 {
		goto L436
	} else {
		goto L437
	}
L407:
	;
	goto L410
L409:
	;
	v2197 = int32(m.ExcTag)
	v2198 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2203 = F__ZN17Json_writer_arrayD2Ev(m, v41+int32(320))
	mBase = m.M
	v2204 = m.ExcPending
	if v2204 != 0 {
		goto L377
	} else {
		goto L435
	}
L410:
	;
	v2120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v2120 != 0 {
		goto L416
	} else {
		goto L417
	}
L412:
	;
	v2184 = int32(m.ExcTag)
	v2185 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2190 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(8))
	mBase = m.M
	v2191 = m.ExcPending
	if v2191 != 0 {
		goto L409
	} else {
		goto L434
	}
L413:
	;
	v2167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2169 = v2082 * int32(296)
	v2170 = v2167 + v2169
	v2171 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2170)), 288, 1))))
	if base.B2i32(v2171 == int32(0))&base.B2i32(v2082 != v1858) != 0 {
		v2291 = v2167
		goto L402
	} else {
		goto L432
	}
L414:
	;
	if v2144 == int32(0) {
		v2165 = v2147
		goto L413
	} else {
		goto L425
	}
L415:
	;
	v2131 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 20, 1))) = uint8(v2131)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v2136 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2120)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 16, 4))) = v2136
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 12, 4))) = v2136
	if v2136 == v2131 {
		v2165 = v2131
		goto L413
	} else {
		goto L420
	}
L416:
	;
	v2121 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2120)), 36, 4)))
	if v2121 == int32(0) {
		goto L415
	} else {
		goto L419
	}
L417:
	;
	goto L418
L418:
	;
	v2124 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 1))) = uint8(v2124)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 8))) = int64(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4))) = int32(16259480)
	v2144 = v2120
	v2147 = v2124
	goto L414
L419:
	;
	goto L418
L420:
	;
	goto L421
L421:
	;
	F__ZN11Json_writer12start_objectEv(m, v2136)
	mBase = m.M
	v2142 = m.ExcPending
	if v2142 != 0 {
		goto L423
	} else {
		goto L424
	}
L422:
	;
	v2143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	v2144 = v2143
	v2147 = v2136
	goto L414
L423:
	;
	goto L409
L424:
	;
	goto L422
L425:
	;
	v2150 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2144)), 36, 4)))
	if v2150 != 0 {
		v2165 = v2147
		goto L413
	} else {
		goto L426
	}
L426:
	;
	if v2147 == int32(0) {
		goto L427
	} else {
		goto L428
	}
L427:
	;
	v2165 = int32(0)
	goto L413
L428:
	;
	goto L429
L429:
	;
	v2154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2158 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2154+v2082*int32(296))), 0, 4)))
	v2160 = F__ZN11Json_writer10add_memberEPKc(m, v2147, int32(8647212))
	mBase = m.M
	v2161 = m.ExcPending
	if v2161 != 0 {
		goto L412
	} else {
		goto L430
	}
L430:
	;
	F__ZN11Json_writer14add_table_nameEPK13st_join_table(m, v2147, v2158)
	mBase = m.M
	v2163 = m.ExcPending
	if v2163 != 0 {
		goto L412
	} else {
		goto L431
	}
L431:
	;
	v2165 = v2147
	goto L413
L432:
	;
	v2176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2170)), 0, 4)))
	F__Z16best_access_pathP4JOINP13st_join_tableyPK8POSITIONjbdPS3_S6_(m, l0, v2176, v2089, v2167, v2082, int32(1), v2088, v2170, v1861)
	mBase = m.M
	v2179 = m.ExcPending
	if v2179 != 0 {
		goto L412
	} else {
		goto L433
	}
L433:
	;
	goto L403
L434:
	;
	{
		m.ExcTag = uint32(v2184)
		m.ExcVals[0] = uint64(v2185)
		m.ExcPending = 1
	}
	goto L409
L435:
	;
	{
		m.ExcTag = uint32(v2197)
		m.ExcVals[0] = uint64(v2198)
		m.ExcPending = 1
	}
	goto L377
L436:
	;
	goto L439
L437:
	;
	goto L438
L438:
	;
	if v2051 == int32(0) {
		goto L444
	} else {
		goto L445
	}
L439:
	;
	F__ZN11Json_writer9end_arrayEv(m, v2079)
	mBase = m.M
	v2220 = m.ExcPending
	if v2220 != 0 {
		goto L441
	} else {
		goto L442
	}
L440:
	;
	goto L438
L441:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v2226 = m.ExcPending
	if v2226 != 0 {
		goto L377
	} else {
		goto L443
	}
L442:
	;
	goto L440
L443:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L444:
	;
	goto L447
L445:
	;
	goto L446
L446:
	;
	v2237 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 272, 4)))
	goto L374
L447:
	;
	F__ZN11Json_writer10end_objectEv(m, v2050)
	mBase = m.M
	v2230 = m.ExcPending
	if v2230 != 0 {
		goto L449
	} else {
		goto L450
	}
L448:
	;
	goto L446
L449:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v2236 = m.ExcPending
	if v2236 != 0 {
		goto L377
	} else {
		goto L451
	}
L450:
	;
	goto L448
L451:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L452:
	;
	v2240 = v2238 + v1917
	base.MemoryCopy(m, v2240, v1861, int32(152))
	v2243 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 6, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 162, 8))) = v2243
	v2245 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v120)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 156, 8))) = v2245
	v2247 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 13, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 193, 8))) = v2247
	v2249 = int32(0)
	base.Simd_p_fx342(m, v118, v2240)
	v2253 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v116)), 13, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 225, 8))) = v2253
	base.Simd_p_fx343(m, v116, v2240)
	v2259 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 260, 4))) = v2259
	base.Simd_p_fx344(m, v114, v2240)
	v2265 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 264, 8))) = v2265
	base.Simd_p_fx345(m, v112, v2240)
	v2271 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v112)), 24, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2240)), 288, 2))) = uint16(v2271)
	v2273 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2274 = v2273 + v1917
	v2275 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2274)), 80, 4)))
	if v2275 == v2249 {
		v2291 = v2273
		goto L402
	} else {
		goto L453
	}
L453:
	;
	v2278 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2274)), 0, 4)))
	v2279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2278)), 28, 4)))
	if v2279 != 0 {
		goto L454
	} else {
		goto L455
	}
L454:
	;
	goto L457
L455:
	;
	v2287 = v2278
	goto L456
L456:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2287)), 28, 4))) = int32(0)
	v2290 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2291 = v2290
	goto L402
L457:
	;
	v2280 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2279)), 0, 4)))
	v2281 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2280)), 4, 4)))
	m.T0[v2281].(func(*base.Module, int32))(m, v2279)
	mBase = m.M
	v2283 = m.ExcPending
	if v2283 != 0 {
		goto L459
	} else {
		goto L460
	}
L458:
	;
	v2284 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2284+v1917)), 0, 4)))
	v2287 = v2286
	goto L456
L459:
	;
	goto L377
L460:
	;
	goto L458
L461:
	;
	goto L464
L462:
	;
	goto L463
L463:
	;
	v2082 = v2082 + int32(1)
	v2088 = base.F64_mul(v2088, v2296)
	v2089 = v2089 & (v2299 ^ int64(-1))
	goto L400
L464:
	;
	F__ZN11Json_writer10end_objectEv(m, v2165)
	mBase = m.M
	v2301 = m.ExcPending
	if v2301 != 0 {
		goto L466
	} else {
		goto L467
	}
L465:
	;
	goto L463
L466:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v2307 = m.ExcPending
	if v2307 != 0 {
		goto L377
	} else {
		goto L468
	}
L467:
	;
	goto L465
L468:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L469:
	;
	{
		m.ExcTag = uint32(v2352)
		m.ExcVals[0] = uint64(v2353)
		m.ExcPending = 1
	}
	goto L35
L470:
	;
	v2401 = int32(0)
	v2402 = int32(1)
	v2403 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 10300, 4)))
	if v2403 == v2401 {
		v2482 = v2402
		v2484 = v2401
		goto L32
	} else {
		goto L471
	}
L471:
	;
	v2406 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2403)), 36, 4)))
	if v2406 != 0 {
		v2482 = v2402
		v2484 = v2401
		goto L32
	} else {
		goto L472
	}
L472:
	;
	v2407 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 1))) = uint8(v2407)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 24, 4))) = int32(16259480)
	v2411 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2403)), 28, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 32, 4))) = v2411
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 28, 4))) = v2411
	if v2411 == v2407 {
		v2482 = v2402
		v2484 = v2401
		goto L32
	} else {
		goto L473
	}
L473:
	;
	F__ZN11Json_writer12start_objectEv(m, v2411)
	mBase = m.M
	v2417 = m.ExcPending
	if v2417 != 0 {
		goto L35
	} else {
		goto L474
	}
L474:
	;
	goto L475
L475:
	;
	v2419 = F__ZN11Json_writer10add_memberEPKc(m, v2411, int32(8415062))
	mBase = m.M
	v2420 = m.ExcPending
	if v2420 != 0 {
		goto L477
	} else {
		goto L478
	}
L476:
	;
	goto L34
L477:
	;
	v2426 = int32(m.ExcTag)
	v2427 = int64(m.ExcVals[0])
	m.ExcPending = 0
	m.G0 = v41
	v2432 = F__ZN18Json_writer_objectD2Ev(m, v41+int32(24))
	mBase = m.M
	v2433 = m.ExcPending
	if v2433 != 0 {
		goto L35
	} else {
		goto L480
	}
L478:
	;
	F__ZN11Json_writer7add_strEPKc(m, v2411, int32(8434343))
	mBase = m.M
	v2424 = m.ExcPending
	if v2424 != 0 {
		goto L477
	} else {
		goto L479
	}
L479:
	;
	goto L476
L480:
	;
	{
		m.ExcTag = uint32(v2426)
		m.ExcVals[0] = uint64(v2427)
		m.ExcPending = 1
	}
	goto L35
L481:
	;
	{
		m.ExcTag = uint32(v2473)
		m.ExcVals[0] = uint64(v2474)
		m.ExcPending = 1
	}
	goto L7
L482:
	;
	goto L483
L483:
	;
	F__ZN11Json_writer10end_objectEv(m, v2484)
	mBase = m.M
	v2497 = m.ExcPending
	if v2497 != 0 {
		goto L485
	} else {
		goto L486
	}
L484:
	;
	v2506 = v2485
	goto L31
L485:
	;
	m.ExcPending = 0
	m.G0 = v41
	F__ZSt9terminatev(m)
	mBase = m.M
	v2503 = m.ExcPending
	if v2503 != 0 {
		goto L7
	} else {
		goto L487
	}
L486:
	;
	goto L484
L487:
	;
	base.Wasm_trap_unreachable()
	for {
	}
L488:
	;
	if v2506 != v171 {
		goto L504
	} else {
		goto L505
	}
L489:
	;
	v2515 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2511)), 0, 4)))
	v2516 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2515)), 0, 4)))
	v2517 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2516)), 440, 8)))
	v2518 = v2517 | v151
	if v2512 == int32(1) {
		v2625 = v2508
		v2644 = v2518
		goto L488
	} else {
		goto L490
	}
L490:
	;
	v2521 = int32(1)
	v2522 = v2506 + v2521
	if v2512&v2521 == int32(0) {
		goto L491
	} else {
		goto L492
	}
L491:
	;
	v2528 = v2522 * int32(296)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2508+v2528)), 272, 4))) = int32(0)
	v2532 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2534 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2528+v2532)), 0, 4)))
	v2535 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2534)), 0, 4)))
	v2536 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2535)), 440, 8)))
	v2540 = v2532
	v2541 = v2506 + int32(2)
	v2543 = v2536 | v2518
	goto L493
L492:
	;
	v2540 = v2508
	v2541 = v2522
	v2543 = v2518
	goto L493
L493:
	;
	if v2512 == int32(2) {
		v2625 = v2540
		v2644 = v2543
		goto L488
	} else {
		goto L494
	}
L494:
	;
	v2550 = v2541 * int32(296)
	v2552 = v2540
	v2554 = v2541
	v2555 = v2506 - v2541
	v2571 = v2543
	goto L495
L495:
	;
	if v2555 != 0 {
		goto L497
	} else {
		goto L498
	}
L496:
	;
	v2625 = v2609
	v2644 = v2616
	goto L488
L497:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2550+v2552+int32(272))), 0, 4))) = int32(0)
	v2592 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2593 = v2592
	goto L499
L498:
	;
	v2593 = v2552
	goto L499
L499:
	;
	v2594 = v2550 + v2593
	v2595 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2594)), 0, 4)))
	v2596 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2595)), 0, 4)))
	v2597 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2596)), 440, 8)))
	if v2506 != v2554+int32(1) {
		goto L500
	} else {
		goto L501
	}
L500:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2594+int32(568))), 0, 4))) = int32(0)
	v2608 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2609 = v2608
	goto L502
L501:
	;
	v2609 = v2593
	goto L502
L502:
	;
	v2613 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2550+v2609+int32(296))), 0, 4)))
	v2614 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2613)), 0, 4)))
	v2615 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2614)), 440, 8)))
	v2616 = v2615 | (v2597 | v2571)
	v2620 = v2554 + int32(2)
	if v2620 != v2513 {
		v2550 = v2550 + int32(592)
		v2552 = v2609
		v2554 = v2620
		v2555 = v2555 - int32(2)
		v2571 = v2616
		goto L495
	} else {
		goto L503
	}
L503:
	;
	goto L496
L504:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174)), 272, 4))) = int32(0)
	v2663 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2664 = v2663
	goto L506
L505:
	;
	v2664 = v2625
	goto L506
L506:
	;
	v2665 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v175)), 0, 4)))
	v2666 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2665)), 440, 8)))
	v2668 = v2506 * int32(824)
	v2669 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2672 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2664+v2510)), 272, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2668+v2669)), 788, 4))) = v2672
	v2674 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v2676 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 232, 4)))
	v2678 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2676+v2510)), 280, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2674+v2668)), 792, 4))) = v2678
	v2684 = v2506
	v2688 = v2666
	v2702 = v2644
	goto L30
L507:
	;
	return
L508:
	;
	{
		m.ExcTag = uint32(v2761)
		m.ExcVals[0] = uint64(v2762)
		m.ExcPending = 1
	}
	goto L507
}

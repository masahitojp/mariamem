package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetCipherSpec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v61 int32
	_ = v61
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v87 int32
	_ = v87
	var v91 int32
	_ = v91
	var v93 int32
	_ = v93
	var v103 int32
	_ = v103
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v119 int32
	_ = v119
	var v126 int32
	_ = v126
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v136 int32
	_ = v136
	var v138 int32
	_ = v138
	var v142 int32
	_ = v142
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v162 int32
	_ = v162
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v172 int32
	_ = v172
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v184 int32
	_ = v184
	var v186 int32
	_ = v186
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v198 int32
	_ = v198
	var v202 int32
	_ = v202
	var v204 int32
	_ = v204
	var v208 int32
	_ = v208
	var v212 int32
	_ = v212
	var v214 int32
	_ = v214
	var v218 int32
	_ = v218
	var v222 int32
	_ = v222
	var v224 int32
	_ = v224
	var v228 int32
	_ = v228
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v244 int32
	_ = v244
	var v250 int32
	_ = v250
	var v252 int32
	_ = v252
	var v260 int32
	_ = v260
	var v265 int32
	_ = v265
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v275 int32
	_ = v275
	var v277 int32
	_ = v277
	var v281 int32
	_ = v281
	var v285 int32
	_ = v285
	var v287 int32
	_ = v287
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v297 int32
	_ = v297
	var v301 int32
	_ = v301
	var v305 int32
	_ = v305
	var v307 int32
	_ = v307
	var v311 int32
	_ = v311
	var v315 int32
	_ = v315
	var v317 int32
	_ = v317
	var v321 int32
	_ = v321
	var v325 int32
	_ = v325
	var v327 int32
	_ = v327
	var v331 int32
	_ = v331
	var v335 int32
	_ = v335
	var v337 int32
	_ = v337
	var v341 int32
	_ = v341
	var v345 int32
	_ = v345
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v355 int32
	_ = v355
	var v357 int32
	_ = v357
	var v361 int32
	_ = v361
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v373 int32
	_ = v373
	var v375 int32
	_ = v375
	var v381 int32
	_ = v381
	var v383 int32
	_ = v383
	var v389 int32
	_ = v389
	var v391 int32
	_ = v391
	var v399 int32
	_ = v399
	var v401 int32
	_ = v401
	var v407 int32
	_ = v407
	var v409 int32
	_ = v409
	var v415 int32
	_ = v415
	var v417 int32
	_ = v417
	var v427 int32
	_ = v427
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v436 int32
	_ = v436
	var v440 int32
	_ = v440
	if l0 != int32(1) {
		v17, v17__h = 0x0, 0x0
		base.Simd_p_v128_store(m, l3, int32(0), v17, v17__h)
		switch l1 - int32(192) {
		case 0:
			switch l2 - int32(8) {
			case 0:
				v212 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v212)
				v214 = int32(5123)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v214)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571844)
				v218 = int32(8)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v218)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 1:
				v222 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v222)
				v224 = int32(5123)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v224)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
				v228 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v228)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 2:
				v232 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v232)
				v234 = int32(5123)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v234)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
				v238 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v238)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			default:
				v440 = int32(-500)
			case 10:
				v156 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v156)
				v158 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v158)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571844)
				v162 = int32(8)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v162)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 11:
				v146 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v146)
				v148 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v148)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
				v152 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v152)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 12:
				v166 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v166)
				v168 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v168)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
				v172 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v172)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 27:
				v192 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v192)
				v194 = int32(8195)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v194)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117702918)
				v198 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v198)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 28:
				v202 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v202)
				v204 = int32(12291)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v204)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768454)
				v208 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v208)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 31:
				v126 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v126)
				v128 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v128)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117702918)
				v132 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v132)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 32:
				v136 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v136)
				v138 = int32(12289)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v138)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768454)
				v142 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v142)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 35:
				v242 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v242)
				v244 = int32(8195)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v244)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703175)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 36:
				v250 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v250)
				v252 = int32(12291)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v252)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768711)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 39:
				v176 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v176)
				v178 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v178)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703175)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 40:
				v184 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v184)
				v186 = int32(12289)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v186)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768711)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			}
			return v440
		case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
			v260 = int32(-500)
			switch l2 - int32(10) {
			case 0:
				v265 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v265)
				v267 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v267)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908548)
				v271 = int32(8)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v271)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 42, 44, 45, 46, 48, 49, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 94, 95, 96:
				v440 = v260
			case 12:
				v325 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v325)
				v327 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v327)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685764)
				v331 = int32(8)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v331)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 37:
				v275 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v275)
				v277 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v277)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
				v281 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v281)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 41:
				v345 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v345)
				v347 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v347)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
				v351 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v351)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 43:
				v295 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v295)
				v297 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v297)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
				v301 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v301)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 47:
				v355 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v355)
				v357 = int32(5121)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v357)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
				v361 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v361)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 50:
				v285 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v285)
				v287 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v287)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
				v291 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v291)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 51:
				v305 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v305)
				v307 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v307)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
				v311 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v311)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 93:
				v315 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v315)
				v317 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v317)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
				v321 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v321)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			case 97:
				v335 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v335)
				v337 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v337)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
				v341 = int32(16)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v341)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
			default:
				switch l2 - int32(156) {
				case 0:
					v365 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v365)
					v367 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v367)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039879)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 1:
					v373 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v373)
					v375 = int32(12289)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v375)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17105415)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 2:
					v381 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v381)
					v383 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v383)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817095)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 3:
					v389 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v389)
					v391 = int32(12289)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v391)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33882631)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				default:
					v440 = v260
				}
			}
			return v440
		case 12:
			switch l2 - int32(19) {
			case 0:
				v27 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v27)
				v29 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v29)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
				if l4 == int32(0) {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v39 | int32(32768)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
					return v440
				}
			case 1:
				v43 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v43)
				v45 = int32(8195)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v45)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
				if l4 == int32(0) {
					return int32(0)
				} else {
					v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v55 | int32(32768)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
					return v440
				}
			case 2:
				v59 = int32(40)
				*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v59)
				v61 = int32(8193)
				*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v61)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817097)
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
				if l4 == int32(0) {
					return int32(0)
				} else {
					v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v71 | int32(32768)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
					return v440
				}
			default:
				switch l2 - int32(168) {
				case 0:
					v75 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v75)
					v77 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v77)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v87 & int32(-32769)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				case 1:
					v91 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v91)
					v93 = int32(8195)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v93)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v103 & int32(-32769)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				case 2:
					v107 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v107)
					v109 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v109)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817097)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v119 & int32(-32769)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				default:
					v440 = int32(-500)
					return v440
				}
			}
		case 16:
			v432 = int32(0)
			if l4 == v432 {
				v440 = v432
			} else {
				v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
				if v435 != 0 {
					v440 = v432
				} else {
					v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
					v440 = v432
				}
			}
			return v440
		default:
			if l1 == int32(19) {
				switch l2 - int32(1) {
				case 0:
					v399 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v399)
					v401 = int32(8210)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v401)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(151257607)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633680)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
					return v440
				case 1:
					v407 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v407)
					v409 = int32(12306)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v409)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(151323143)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
					return v440
				case 2:
					v415 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v415)
					v417 = int32(8210)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v417)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(151257609)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v427 & int32(-32769)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				default:
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
					return v440
				}
			} else {
				v260 = int32(-500)
				switch l2 - int32(10) {
				case 0:
					v265 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v265)
					v267 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v267)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908548)
					v271 = int32(8)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v271)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 42, 44, 45, 46, 48, 49, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 94, 95, 96:
					v440 = v260
				case 12:
					v325 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v325)
					v327 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v327)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685764)
					v331 = int32(8)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v331)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 37:
					v275 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v275)
					v277 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v277)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
					v281 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v281)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 41:
					v345 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v345)
					v347 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v347)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
					v351 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v351)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 43:
					v295 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v295)
					v297 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v297)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
					v301 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v301)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 47:
					v355 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v355)
					v357 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v357)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
					v361 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v361)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 50:
					v285 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v285)
					v287 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v287)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
					v291 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v291)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 51:
					v305 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v305)
					v307 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v307)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
					v311 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v311)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 93:
					v315 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v315)
					v317 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v317)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
					v321 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v321)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 97:
					v335 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v335)
					v337 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v337)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
					v341 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v341)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				default:
					switch l2 - int32(156) {
					case 0:
						v365 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v365)
						v367 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v367)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039879)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 1:
						v373 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v373)
						v375 = int32(12289)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v375)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17105415)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 2:
						v381 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v381)
						v383 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v383)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817095)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 3:
						v389 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v389)
						v391 = int32(12289)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v391)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33882631)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					default:
						v440 = v260
					}
				}
				return v440
			}
		}
	} else {
		v10 = F_CipherRequires(m, l1, l2, int32(4))
		mBase = m.M
		if v10^int32(1) == int32(1) {
			v17, v17__h = 0x0, 0x0
			base.Simd_p_v128_store(m, l3, int32(0), v17, v17__h)
			switch l1 - int32(192) {
			case 0:
				switch l2 - int32(8) {
				case 0:
					v212 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v212)
					v214 = int32(5123)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v214)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571844)
					v218 = int32(8)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v218)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 1:
					v222 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v222)
					v224 = int32(5123)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v224)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
					v228 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v228)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 2:
					v232 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v232)
					v234 = int32(5123)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v234)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
					v238 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v238)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				default:
					v440 = int32(-500)
				case 10:
					v156 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v156)
					v158 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v158)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571844)
					v162 = int32(8)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v162)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 11:
					v146 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v146)
					v148 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v148)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
					v152 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v152)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 12:
					v166 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v166)
					v168 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v168)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117571846)
					v172 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v172)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 27:
					v192 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v192)
					v194 = int32(8195)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v194)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117702918)
					v198 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v198)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 28:
					v202 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v202)
					v204 = int32(12291)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v204)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768454)
					v208 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v208)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 31:
					v126 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v126)
					v128 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v128)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117702918)
					v132 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v132)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 32:
					v136 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v136)
					v138 = int32(12289)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v138)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768454)
					v142 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v142)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 35:
					v242 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v242)
					v244 = int32(8195)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v244)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703175)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 36:
					v250 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v250)
					v252 = int32(12291)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v252)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768711)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 39:
					v176 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v176)
					v178 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v178)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703175)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 40:
					v184 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v184)
					v186 = int32(12289)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v186)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117768711)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				}
				return v440
			case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15:
				v260 = int32(-500)
				switch l2 - int32(10) {
				case 0:
					v265 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v265)
					v267 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v267)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908548)
					v271 = int32(8)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v271)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 42, 44, 45, 46, 48, 49, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 94, 95, 96:
					v440 = v260
				case 12:
					v325 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v325)
					v327 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v327)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685764)
					v331 = int32(8)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v331)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 37:
					v275 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v275)
					v277 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v277)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
					v281 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v281)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 41:
					v345 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v345)
					v347 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v347)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
					v351 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v351)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 43:
					v295 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v295)
					v297 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v297)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
					v301 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v301)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 47:
					v355 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v355)
					v357 = int32(5121)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v357)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
					v361 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v361)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 50:
					v285 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v285)
					v287 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v287)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
					v291 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v291)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 51:
					v305 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v305)
					v307 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v307)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
					v311 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v311)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 93:
					v315 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v315)
					v317 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v317)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
					v321 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v321)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				case 97:
					v335 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v335)
					v337 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v337)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
					v341 = int32(16)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v341)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
					v432 = int32(0)
					if l4 == v432 {
						v440 = v432
					} else {
						v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
						if v435 != 0 {
							v440 = v432
						} else {
							v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
							v440 = v432
						}
					}
				default:
					switch l2 - int32(156) {
					case 0:
						v365 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v365)
						v367 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v367)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039879)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 1:
						v373 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v373)
						v375 = int32(12289)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v375)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17105415)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 2:
						v381 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v381)
						v383 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v383)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817095)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 3:
						v389 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v389)
						v391 = int32(12289)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v391)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33882631)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					default:
						v440 = v260
					}
				}
				return v440
			case 12:
				switch l2 - int32(19) {
				case 0:
					v27 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v27)
					v29 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v29)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v39 | int32(32768)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				case 1:
					v43 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v43)
					v45 = int32(8195)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v45)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v55 | int32(32768)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				case 2:
					v59 = int32(40)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v59)
					v61 = int32(8193)
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v61)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817097)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
					if l4 == int32(0) {
						return int32(0)
					} else {
						v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v71 | int32(32768)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				default:
					switch l2 - int32(168) {
					case 0:
						v75 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v75)
						v77 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v77)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
						if l4 == int32(0) {
							return int32(0)
						} else {
							v87 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v87 & int32(-32769)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
							return v440
						}
					case 1:
						v91 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v91)
						v93 = int32(8195)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v93)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(117703177)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
						if l4 == int32(0) {
							return int32(0)
						} else {
							v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v103 & int32(-32769)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
							return v440
						}
					case 2:
						v107 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v107)
						v109 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v109)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817097)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
						if l4 == int32(0) {
							return int32(0)
						} else {
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v119 & int32(-32769)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
							return v440
						}
					default:
						v440 = int32(-500)
						return v440
					}
				}
			case 16:
				v432 = int32(0)
				if l4 == v432 {
					v440 = v432
				} else {
					v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
					if v435 != 0 {
						v440 = v432
					} else {
						v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
						v440 = v432
					}
				}
				return v440
			default:
				if l1 == int32(19) {
					switch l2 - int32(1) {
					case 0:
						v399 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v399)
						v401 = int32(8210)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v401)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(151257607)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633680)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					case 1:
						v407 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v407)
						v409 = int32(12306)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v409)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(151323143)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					case 2:
						v415 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v415)
						v417 = int32(8210)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v417)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(151257609)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347633696)
						if l4 == int32(0) {
							return int32(0)
						} else {
							v427 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v427 & int32(-32769)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
							return v440
						}
					default:
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
						return v440
					}
				} else {
					v260 = int32(-500)
					switch l2 - int32(10) {
					case 0:
						v265 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v265)
						v267 = int32(5121)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v267)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908548)
						v271 = int32(8)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v271)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 38, 39, 40, 42, 44, 45, 46, 48, 49, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 94, 95, 96:
						v440 = v260
					case 12:
						v325 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v325)
						v327 = int32(5121)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v327)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685764)
						v331 = int32(8)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v331)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(524312)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 37:
						v275 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v275)
						v277 = int32(5121)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v277)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
						v281 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v281)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 41:
						v345 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v345)
						v347 = int32(5121)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v347)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
						v351 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v351)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 43:
						v295 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v295)
						v297 = int32(5121)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v297)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(16908550)
						v301 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v301)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 47:
						v355 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v355)
						v357 = int32(5121)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v357)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33685766)
						v361 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v361)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 50:
						v285 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v285)
						v287 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v287)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
						v291 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v291)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 51:
						v305 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v305)
						v307 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v307)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039622)
						v311 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v311)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 93:
						v315 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v315)
						v317 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v317)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
						v321 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v321)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048592)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					case 97:
						v335 = int32(40)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v335)
						v337 = int32(8193)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v337)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33816838)
						v341 = int32(16)
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 4, 2))) = uint16(v341)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(1048608)
						v432 = int32(0)
						if l4 == v432 {
							v440 = v432
						} else {
							v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
							if v435 != 0 {
								v440 = v432
							} else {
								v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
								v440 = v432
							}
						}
					default:
						switch l2 - int32(156) {
						case 0:
							v365 = int32(40)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v365)
							v367 = int32(8193)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v367)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17039879)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
						case 1:
							v373 = int32(40)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v373)
							v375 = int32(12289)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v375)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(17105415)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
						case 2:
							v381 = int32(40)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v381)
							v383 = int32(8193)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v383)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33817095)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109392)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
						case 3:
							v389 = int32(40)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 14, 1))) = uint8(v389)
							v391 = int32(12289)
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 2))) = uint16(v391)
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 8, 4))) = int32(33882631)
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = int64(4503668347109408)
							v432 = int32(0)
							if l4 == v432 {
								v440 = v432
							} else {
								v435 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 12, 1))))
								if v435 != 0 {
									v440 = v432
								} else {
									v436 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 8, 4))) = v436 | int32(2097152)
									v440 = v432
								}
							}
						default:
							v440 = v260
						}
					}
					return v440
				}
			}
		} else {
			return int32(-500)
		}
	}
}
func F_SetCipherSpecs(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	v5 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 805, 1))))
	v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 817, 1))))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 818, 1))))
	v14 = F_GetCipherSpec(m, v5&int32(3), v8, v9, l0+int32(498), l0+int32(800))
	mBase = m.M
	if v14 != 0 {
	} else {
		v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 494, 1))))
		if v15 != int32(3) {
		} else {
			v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 495, 1))))
			if v18 == int32(0) {
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 188, 4))) = int32(722)
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v23 | int32(524288)
				if v18 == int32(1) {
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v23 | int32(1572864)
					if base.Ui32(v18) < base.Ui32(int32(4)) {
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v23 | int32(3670016)
					}
				}
			}
		}
	}
	return v14
}
func F_cipherExtraData(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 507, 1))))
	if v3 == int32(2) {
		v6 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 504, 2))))
		v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 506, 1))))
		if v9 == int32(9) {
			v12 = v6
		} else {
			v12 = v6 + int32(8)
		}
		return v12
	} else {
		v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 511, 1))))
		v15 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 502, 2))))
		v16 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 500, 2))))
		return v14 + (v15 + v16)
	}
}

package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"sync/atomic"
	"unsafe"
)

func F__ZNSt3__210to_wstringEi(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v77 int32
	_ = v77
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v95 int32
	_ = v95
	var v100 int32
	_ = v100
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int32
	_ = v110
	var v112 int32
	_ = v112
	var v121 int32
	_ = v121
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v132 int32
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v138 int32
	_ = v138
	var v147 int32
	_ = v147
	var v154 int32
	_ = v154
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v162 int32
	_ = v162
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v174 int32
	_ = v174
	var v177 int32
	_ = v177
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v196 int32
	_ = v196
	var v197 int32
	_ = v197
	var v198 int32
	_ = v198
	var v201 int32
	_ = v201
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v221 int32
	_ = v221
	var v226 int32
	_ = v226
	var v230 int32
	_ = v230
	var v233 int32
	_ = v233
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v238 int32
	_ = v238
	var v242 int32
	_ = v242
	var v243 int32
	_ = v243
	var v244 int32
	_ = v244
	var v247 int32
	_ = v247
	var v251 int32
	_ = v251
	var v252 int32
	_ = v252
	var v254 int32
	_ = v254
	var v255 int32
	_ = v255
	var v258 int32
	_ = v258
	var v267 int32
	_ = v267
	var v271 int32
	_ = v271
	var v273 int32
	_ = v273
	var v277 int32
	_ = v277
	var v278 int32
	_ = v278
	var v279 int32
	_ = v279
	var v282 int32
	_ = v282
	var v286 int32
	_ = v286
	var v287 int32
	_ = v287
	var v288 int32
	_ = v288
	var v291 int32
	_ = v291
	var v295 int32
	_ = v295
	var v296 int32
	_ = v296
	var v298 int32
	_ = v298
	var v299 int32
	_ = v299
	var v302 int32
	_ = v302
	var v311 int32
	_ = v311
	var v318 int32
	_ = v318
	var v319 int32
	_ = v319
	var v323 int32
	_ = v323
	var v330 int32
	_ = v330
	var v335 int32
	_ = v335
	var v336 int32
	_ = v336
	var v342 int32
	_ = v342
	var v352 int32
	_ = v352
	var v359 int32
	_ = v359
	var v360 int32
	_ = v360
	var v362 int32
	_ = v362
	var v365 int32
	_ = v365
	var v367 int32
	_ = v367
	var v368 int32
	_ = v368
	var v370 int32
	_ = v370
	var v372 int32
	_ = v372
	var v373 int32
	_ = v373
	var v374 int32
	_ = v374
	var v384 int32
	_ = v384
	var v385 int32
	_ = v385
	var v390 int32
	_ = v390
	var v392 int32
	_ = v392
	var v396 int32
	_ = v396
	var v398 int32
	_ = v398
	var v402 int32
	_ = v402
	var v408 int32
	_ = v408
	var v414 int32
	_ = v414
	var v420 int32
	_ = v420
	var v426 int32
	_ = v426
	var v432 int32
	_ = v432
	var v435 int32
	_ = v435
	var v437 int32
	_ = v437
	var v439 int32
	_ = v439
	var v451 int32
	_ = v451
	v7 = m.G0
	v8 = int32(16)
	v9 = v7 - v8
	m.G0 = v9
	v12 = v9 + v8
	if l1 < int32(0) {
		v17 = int32(45)
		*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 5, 1))) = uint8(v17)
		v23 = int32(0) - l1
		v24 = v9 + int32(6)
	} else {
		v23 = l1
		v24 = v9 + int32(5)
	}
	v25 = v12 - v24
	if v25 <= int32(9) {
		v29 = int32(1)
		v36 = int32(base.Ui32((int32(32)-base.I32_clz(v23|v29))*int32(1233)) >> (uint(int32(12)) % 32))
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36<<(uint(int32(2))%32))), 8963904, 4)))
		if v25 < v36-base.B2i32(base.Ui32(v23) < base.Ui32(v39))+v29 {
			v319 = v12
		} else {
			if base.Ui32(v23) <= base.Ui32(int32(999999)) {
				if base.Ui32(v23) <= base.Ui32(int32(9999)) {
					if base.Ui32(v23) <= base.Ui32(int32(99)) {
						if base.Ui32(v23) <= base.Ui32(int32(9)) {
							v57 = v23 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v57)
							v318 = v24 + int32(1)
						} else {
							v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(1))%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v63)
							v318 = v24 + int32(2)
						}
					} else {
						v68 = v23 & int32(65535)
						v70 = base.I32_div_u_s(v68, int32(100))
						if base.Ui32(v23) <= base.Ui32(int32(999)) {
							v74 = v70 | int32(48)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v74)
							v77 = base.I32_rem_u_s(v68, int32(100))
							v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(1))%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v80)
							v318 = v24 + int32(3)
						} else {
							v84 = int32(1)
							v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70<<(uint(v84)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v86)
							v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v23-v70*int32(100))&int32(65535)<<(uint(v84)%32))), 8963952, 2))))
							*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v95)
							v318 = v24 + int32(4)
						}
					}
				} else {
					v100 = base.I32_div_u_s(v23, int32(10000))
					if base.Ui32(v23) <= base.Ui32(int32(99999)) {
						v104 = v100 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v104)
						v107 = base.I32_rem_u_s(v23, int32(10000))
						v108 = int32(100)
						v109 = base.I32_div_u_s(v107, v108)
						v110 = int32(1)
						v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v110)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v112)
						v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v107-v109*v108)&int32(65535)<<(uint(v110)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v121)
						v318 = v24 + int32(5)
					} else {
						v125 = int32(1)
						v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v125)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v127)
						v131 = v23 - v100*int32(10000)
						v132 = int32(65535)
						v134 = int32(100)
						v135 = base.I32_div_u_s(v131&v132, v134)
						v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135<<(uint(v125)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v138)
						v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v131-v135*v134)&v132<<(uint(v125)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v147)
						v318 = v24 + int32(6)
					}
				}
			} else {
				if base.Ui32(v23) <= base.Ui32(int32(99999999)) {
					v154 = base.I32_div_u_s(v23, int32(1000000))
					if base.Ui32(v23) <= base.Ui32(int32(9999999)) {
						v158 = v154 + int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v158)
						v161 = base.I32_rem_u_s(v23, int32(1000000))
						v162 = int32(10000)
						v163 = base.I32_div_u_s(v161, v162)
						v164 = int32(1)
						v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v164)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v166)
						v170 = v161 - v163*v162
						v171 = int32(65535)
						v173 = int32(100)
						v174 = base.I32_div_u_s(v170&v171, v173)
						v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174<<(uint(v164)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v177)
						v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v170-v174*v173)&v171<<(uint(v164)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v186)
						v318 = v24 + int32(7)
					} else {
						v190 = int32(1)
						v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(v190)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v192)
						v196 = v23 - v154*int32(1000000)
						v197 = int32(10000)
						v198 = base.I32_div_u_s(v196, v197)
						v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(v190)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v201)
						v205 = v196 - v198*v197
						v206 = int32(65535)
						v208 = int32(100)
						v209 = base.I32_div_u_s(v205&v206, v208)
						v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209<<(uint(v190)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v212)
						v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v205-v209*v208)&v206<<(uint(v190)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v221)
						v318 = v24 + int32(8)
					}
				} else {
					v226 = base.I32_div_u_s(v23, int32(100000000))
					if base.Ui32(v23) <= base.Ui32(int32(999999999)) {
						v230 = v226 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v230)
						v233 = base.I32_rem_u_s(v23, int32(100000000))
						v234 = int32(1000000)
						v235 = base.I32_div_u_s(v233, v234)
						v236 = int32(1)
						v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235<<(uint(v236)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v238)
						v242 = v233 - v235*v234
						v243 = int32(10000)
						v244 = base.I32_div_u_s(v242, v243)
						v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244<<(uint(v236)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v247)
						v251 = v242 - v244*v243
						v252 = int32(65535)
						v254 = int32(100)
						v255 = base.I32_div_u_s(v251&v252, v254)
						v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255<<(uint(v236)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v258)
						v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v251-v255*v254)&v252<<(uint(v236)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v267)
						v318 = v24 + int32(9)
					} else {
						v271 = int32(1)
						v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226<<(uint(v271)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v273)
						v277 = v23 - v226*int32(100000000)
						v278 = int32(1000000)
						v279 = base.I32_div_u_s(v277, v278)
						v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279<<(uint(v271)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v282)
						v286 = v277 - v279*v278
						v287 = int32(10000)
						v288 = base.I32_div_u_s(v286, v287)
						v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(v271)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v291)
						v295 = v286 - v288*v287
						v296 = int32(65535)
						v298 = int32(100)
						v299 = base.I32_div_u_s(v295&v296, v298)
						v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299<<(uint(v271)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v302)
						v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v295-v299*v298)&v296<<(uint(v271)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v311)
						v318 = v24 + int32(10)
					}
				}
			}
			v319 = v318
		}
	} else {
		if base.Ui32(v23) <= base.Ui32(int32(999999)) {
			if base.Ui32(v23) <= base.Ui32(int32(9999)) {
				if base.Ui32(v23) <= base.Ui32(int32(99)) {
					if base.Ui32(v23) <= base.Ui32(int32(9)) {
						v57 = v23 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v57)
						v318 = v24 + int32(1)
					} else {
						v63 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23<<(uint(int32(1))%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v63)
						v318 = v24 + int32(2)
					}
				} else {
					v68 = v23 & int32(65535)
					v70 = base.I32_div_u_s(v68, int32(100))
					if base.Ui32(v23) <= base.Ui32(int32(999)) {
						v74 = v70 | int32(48)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v74)
						v77 = base.I32_rem_u_s(v68, int32(100))
						v80 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77<<(uint(int32(1))%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v80)
						v318 = v24 + int32(3)
					} else {
						v84 = int32(1)
						v86 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v70<<(uint(v84)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v86)
						v95 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v23-v70*int32(100))&int32(65535)<<(uint(v84)%32))), 8963952, 2))))
						*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v95)
						v318 = v24 + int32(4)
					}
				}
			} else {
				v100 = base.I32_div_u_s(v23, int32(10000))
				if base.Ui32(v23) <= base.Ui32(int32(99999)) {
					v104 = v100 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v104)
					v107 = base.I32_rem_u_s(v23, int32(10000))
					v108 = int32(100)
					v109 = base.I32_div_u_s(v107, v108)
					v110 = int32(1)
					v112 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109<<(uint(v110)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v112)
					v121 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v107-v109*v108)&int32(65535)<<(uint(v110)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v121)
					v318 = v24 + int32(5)
				} else {
					v125 = int32(1)
					v127 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v100<<(uint(v125)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v127)
					v131 = v23 - v100*int32(10000)
					v132 = int32(65535)
					v134 = int32(100)
					v135 = base.I32_div_u_s(v131&v132, v134)
					v138 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v135<<(uint(v125)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v138)
					v147 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v131-v135*v134)&v132<<(uint(v125)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v147)
					v318 = v24 + int32(6)
				}
			}
		} else {
			if base.Ui32(v23) <= base.Ui32(int32(99999999)) {
				v154 = base.I32_div_u_s(v23, int32(1000000))
				if base.Ui32(v23) <= base.Ui32(int32(9999999)) {
					v158 = v154 + int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v158)
					v161 = base.I32_rem_u_s(v23, int32(1000000))
					v162 = int32(10000)
					v163 = base.I32_div_u_s(v161, v162)
					v164 = int32(1)
					v166 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163<<(uint(v164)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v166)
					v170 = v161 - v163*v162
					v171 = int32(65535)
					v173 = int32(100)
					v174 = base.I32_div_u_s(v170&v171, v173)
					v177 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v174<<(uint(v164)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v177)
					v186 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v170-v174*v173)&v171<<(uint(v164)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v186)
					v318 = v24 + int32(7)
				} else {
					v190 = int32(1)
					v192 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154<<(uint(v190)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v192)
					v196 = v23 - v154*int32(1000000)
					v197 = int32(10000)
					v198 = base.I32_div_u_s(v196, v197)
					v201 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v198<<(uint(v190)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v201)
					v205 = v196 - v198*v197
					v206 = int32(65535)
					v208 = int32(100)
					v209 = base.I32_div_u_s(v205&v206, v208)
					v212 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v209<<(uint(v190)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v212)
					v221 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v205-v209*v208)&v206<<(uint(v190)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v221)
					v318 = v24 + int32(8)
				}
			} else {
				v226 = base.I32_div_u_s(v23, int32(100000000))
				if base.Ui32(v23) <= base.Ui32(int32(999999999)) {
					v230 = v226 | int32(48)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))) = uint8(v230)
					v233 = base.I32_rem_u_s(v23, int32(100000000))
					v234 = int32(1000000)
					v235 = base.I32_div_u_s(v233, v234)
					v236 = int32(1)
					v238 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235<<(uint(v236)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 1, 2))) = uint16(v238)
					v242 = v233 - v235*v234
					v243 = int32(10000)
					v244 = base.I32_div_u_s(v242, v243)
					v247 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v244<<(uint(v236)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 3, 2))) = uint16(v247)
					v251 = v242 - v244*v243
					v252 = int32(65535)
					v254 = int32(100)
					v255 = base.I32_div_u_s(v251&v252, v254)
					v258 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v255<<(uint(v236)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 5, 2))) = uint16(v258)
					v267 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v251-v255*v254)&v252<<(uint(v236)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 7, 2))) = uint16(v267)
					v318 = v24 + int32(9)
				} else {
					v271 = int32(1)
					v273 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v226<<(uint(v271)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 2))) = uint16(v273)
					v277 = v23 - v226*int32(100000000)
					v278 = int32(1000000)
					v279 = base.I32_div_u_s(v277, v278)
					v282 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v279<<(uint(v271)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 2, 2))) = uint16(v282)
					v286 = v277 - v279*v278
					v287 = int32(10000)
					v288 = base.I32_div_u_s(v286, v287)
					v291 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v288<<(uint(v271)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 4, 2))) = uint16(v291)
					v295 = v286 - v288*v287
					v296 = int32(65535)
					v298 = int32(100)
					v299 = base.I32_div_u_s(v295&v296, v298)
					v302 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299<<(uint(v271)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 6, 2))) = uint16(v302)
					v311 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32((v295-v299*v298)&v296<<(uint(v271)%32))), 8963952, 2))))
					*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 2))) = uint16(v311)
					v318 = v24 + int32(10)
				}
			}
		}
		v319 = v318
	}
	v323 = v319 - (v9 + int32(5))
	if base.Ui32(v323) < base.Ui32(int32(1073741816)) {
		if base.Ui32(v323) <= base.Ui32(int32(1)) {
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))) = uint8(v323)
			v342 = l0
			if v9+int32(5) == v319 {
				v439 = v342
			} else {
				v352 = (v319 - (v9 + int32(5))) & int32(7)
				if v352 == int32(0) {
					v373 = v342
					v374 = v9 + int32(5)
				} else {
					v359 = v342
					v360 = v9 + int32(5)
					v362 = v352
					for {
						v365 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v365
						v367 = int32(1)
						v368 = v360 + v367
						v370 = v359 + int32(4)
						v372 = v362 - v367
						if v372 != 0 {
							v359 = v370
							v360 = v368
							v362 = v372
							continue
						} else {
							break
						}
						break
					}
					v373 = v370
					v374 = v368
				}
				if base.Ui32(int32(-8)) < base.Ui32(v9+int32(5)-v319) {
					v439 = v373
				} else {
					v384 = v373
					v385 = v374
					for {
						v390 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v390
						v392 = int32(4)
						v396 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(1))), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v392)), 0, 4))) = v396
						v398 = int32(8)
						v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(2))), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v398)), 0, 4))) = v402
						v408 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(3))), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(12))), 0, 4))) = v408
						v414 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+v392)), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(16))), 0, 4))) = v414
						v420 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(5))), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(20))), 0, 4))) = v420
						v426 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(6))), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(24))), 0, 4))) = v426
						v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(7))), 0, 1))))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(28))), 0, 4))) = v432
						v435 = v384 + int32(32)
						v437 = v385 + v398
						if v437 != v319 {
							v384 = v435
							v385 = v437
							continue
						} else {
							break
						}
						break
					}
					v439 = v435
				}
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4))) = int32(0)
			m.G0 = v9 + int32(16)
			return
		} else {
			v330 = v323 | int32(1)
			v335 = F__Znwm(m, v330<<(uint(int32(2))%32)+int32(4))
			mBase = m.M
			v336 = m.ExcPending
			if v336 != 0 {
				return
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v330 - int32(2147483647)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v335
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v323
				v342 = v335
				if v9+int32(5) == v319 {
					v439 = v342
				} else {
					v352 = (v319 - (v9 + int32(5))) & int32(7)
					if v352 == int32(0) {
						v373 = v342
						v374 = v9 + int32(5)
					} else {
						v359 = v342
						v360 = v9 + int32(5)
						v362 = v352
						for {
							v365 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v360)), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v359)), 0, 4))) = v365
							v367 = int32(1)
							v368 = v360 + v367
							v370 = v359 + int32(4)
							v372 = v362 - v367
							if v372 != 0 {
								v359 = v370
								v360 = v368
								v362 = v372
								continue
							} else {
								break
							}
							break
						}
						v373 = v370
						v374 = v368
					}
					if base.Ui32(int32(-8)) < base.Ui32(v9+int32(5)-v319) {
						v439 = v373
					} else {
						v384 = v373
						v385 = v374
						for {
							v390 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385)), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384)), 0, 4))) = v390
							v392 = int32(4)
							v396 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(1))), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v392)), 0, 4))) = v396
							v398 = int32(8)
							v402 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(2))), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+v398)), 0, 4))) = v402
							v408 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(3))), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(12))), 0, 4))) = v408
							v414 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+v392)), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(16))), 0, 4))) = v414
							v420 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(5))), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(20))), 0, 4))) = v420
							v426 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(6))), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(24))), 0, 4))) = v426
							v432 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v385+int32(7))), 0, 1))))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v384+int32(28))), 0, 4))) = v432
							v435 = v384 + int32(32)
							v437 = v385 + v398
							if v437 != v319 {
								v384 = v435
								v385 = v437
								continue
							} else {
								break
							}
							break
						}
						v439 = v435
					}
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v439)), 0, 4))) = int32(0)
				m.G0 = v9 + int32(16)
				return
			}
		}
	} else {
		F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
		mBase = m.M
		v451 = m.ExcPending
		if v451 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__211this_thread9sleep_forERKNS_6chrono8durationIxNS_5ratioILx1ELx1000000000EEEEE(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int64
	_ = v10
	var v14 int64
	_ = v14
	var v18 int64
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v41 int32
	_ = v41
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v74 int32
	_ = v74
	var v75 int64
	_ = v75
	var v76 int64
	_ = v76
	var v79 int64
	_ = v79
	var v86 int64
	_ = v86
	var v88 int64
	_ = v88
	var v90 int64
	_ = v90
	var v93 int64
	_ = v93
	var v96 int64
	_ = v96
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v128 int32
	_ = v128
	var v132 int32
	_ = v132
	var v135 int32
	_ = v135
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v10 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	if v10 <= int64(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v8 + int32(16)
	return
L2:
	;
	v14 = base.I64_div_u_s(v10, int64(1000000000))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8))) = v14
	v18 = v14*int64(3294967296) + v10
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = uint32(v18)
	v20 = m.G1
	goto L3
L3:
	;
	v26 = int32(0)
	v27 = int64(0)
	v32 = m.G0
	v34 = v32 - int32(112)
	m.G0 = v34
	v37 = v34 + int32(104)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 8))) = v27
	v41 = v34 + int32(80)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 8))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(96))), 0, 8))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(88))), 0, 8))) = v27
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+int32(72))), 0, 8))) = v27
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 2))) = uint16(v26)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 4))) = v26
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 64, 8))) = v27
	v62 = int32(28)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
	if base.Ui32(int32(999999999)) < base.Ui32(v63) {
		v122 = v62
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L1
L5:
	;
	if v122 != 0 {
		goto L19
	} else {
		goto L20
	}
L6:
	;
	m.G0 = v34 + int32(112)
	goto L5
L7:
	;
	v66 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 8)))
	if v66 < int64(0) {
		v122 = v62
		goto L6
	} else {
		goto L8
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4))) = int32(0)
	F___muloti4(m, v34, v66, v34+int32(20))
	mBase = m.M
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 20, 4)))
	v75 = int64(0)
	v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 8, 8)))
	v79 = v75 - v76&int64(1)
	if v74|base.B2i32(v79^v76 != v75) != 0 {
		v122 = v62
		goto L6
	} else {
		goto L9
	}
L9:
	;
	if v79 < int64(0) {
		v122 = v62
		goto L6
	} else {
		goto L10
	}
L10:
	;
	v86 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 0, 8)))
	v88 = v86 + base.I64_extend_i32_u(v63)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 8))) = v88
	v90 = int64(0)
	v93 = base.I64_extend_i32_u(base.B2i32(base.Ui64(v88) < base.Ui64(v86))) + v79
	v96 = v90 - v93&int64(1)
	if v96^v93 != v90 {
		v122 = v62
		goto L6
	} else {
		goto L11
	}
L11:
	;
	if v96 < int64(0) {
		v122 = v62
		goto L6
	} else {
		goto L12
	}
L12:
	;
	if v88 == int64(0) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 88, 8))) = int64(1)
	goto L15
L14:
	;
	goto L15
L15:
	;
	v115 = F___wasi_poll_oneoff(m, v34-int32(-64), v34+int32(24), int32(1), v34+int32(60))
	mBase = m.M
	v116 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34)), 32, 2))))
	if (v115|v116)&int32(65535) != 0 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v120 = int32(58)
	goto L18
L17:
	;
	v120 = int32(0)
	goto L18
L18:
	;
	v122 = v120
	goto L6
L19:
	;
	v128 = m.G1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v128)), 0, 4))) = v122
	v132 = int32(-1)
	goto L21
L20:
	;
	v132 = int32(0)
	goto L21
L21:
	;
	if v132 != int32(-1) {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 4)))
	if v135 == int32(27) {
		goto L3
	} else {
		goto L23
	}
L23:
	;
	goto L4
}
func F__ZNSt3__215numpunct_bynameIwEC2EPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int64
	_ = v22
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	v5 = m.G0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8))) = int64(0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = int64(188978561070)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2 - int32(1)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+int32(24))), 0, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503668)
	F__ZNSt3__215numpunct_bynameIwE6__initEPKc(m, l0, l1)
	mBase = m.M
	v20 = m.ExcPending
	if v20 != 0 {
		v21 = int32(m.ExcTag)
		v22 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v5
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(16503544)
		v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 27, 1))))
		if v27 < int32(0) {
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
			v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			F___wrap_free(m, v31)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v21)
			m.ExcVals[0] = uint64(v22)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__215time_get_bynameIcNS_19istreambuf_iteratorIcNS_11char_traitsIcEEEEED2Ev(m *base.Module, l0 int32) int32 {
	var v7 int32
	_ = v7
	F__ZNSt3__218__time_get_storageIcED2B8ne200100Ev(m, l0+int32(12))
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return l0
	}
}
func F__ZNSt3__216__throw_bad_castB8ne200100Ev(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v9 int32
	_ = v9
	v2 = F___cxa_allocate_exception(m, int32(4))
	mBase = m.M
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 0, 4))) = int32(8959544)
		F___cxa_throw(m, v2, int32(8959616), int32(13))
		mBase = m.M
		v9 = m.ExcPending
		if v9 != 0 {
			return
		} else {
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func F__ZNSt3__216generic_categoryEv(m *base.Module) int32 {
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = base.AtomicLoad32_8u(m, int32(18890972), int32(0))
	if v3&int32(1) != 0 {
		return int32(18128732)
	} else {
		v7 = F___cxa_guard_acquire(m, int32(18890972))
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 == int32(0) {
				return int32(18128732)
			} else {
				F___cxa_guard_release(m, int32(18890972))
				v15 = m.ExcPending
				if v15 != 0 {
					return int32(0)
				} else {
					return int32(18128732)
				}
			}
		}
	}
}
func F__ZNSt3__221__throw_runtime_errorEPKc(m *base.Module, l0 int32) {
	var v4 int32
	_ = v4
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int64
	_ = v12
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	v4 = m.G0
	v6 = F___cxa_allocate_exception(m, int32(8))
	v7 = m.ExcPending
	if v7 != 0 {
		v10 = int32(0)
		v11 = int32(m.ExcTag)
		v12 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v4
		F___cxa_free_exception(m, v10)
		v16 = m.ExcPending
		if v16 != 0 {
		} else {
			{
				m.ExcTag = uint32(v11)
				m.ExcVals[0] = uint64(v12)
				m.ExcPending = 1
			}
		}
		return
	} else {
		v8 = F__ZNSt13runtime_errorC2EPKc(m, v6, l0)
		v9 = m.ExcPending
		if v9 != 0 {
			v10 = v6
			v11 = int32(m.ExcTag)
			v12 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v4
			F___cxa_free_exception(m, v10)
			v16 = m.ExcPending
			if v16 != 0 {
			} else {
				{
					m.ExcTag = uint32(v11)
					m.ExcVals[0] = uint64(v12)
					m.ExcPending = 1
				}
			}
			return
		} else {
			F___cxa_throw(m, v6, int32(8963720), int32(70))
			v21 = m.ExcPending
			if v21 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__225__num_get_signed_integralB8ne200100IlEET_PKcS3_Rji(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int64
	_ = v35
	var v40 int32
	_ = v40
	var v48 int32
	_ = v48
	var v52 int64
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v92 int32
	_ = v92
	v10 = m.G0
	v12 = v10 - int32(16)
	m.G0 = v12
	if l0 != l1 {
		v15 = m.G1
		v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
		v17 = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v17
		v21 = base.AtomicLoad32_8u(m, int32(27464524), v17)
		if v21&int32(1) != 0 {
			v52 = F_strtoll(m, l0, v12+int32(12), l3)
			mBase = m.M
			v53 = m.ExcPending
			if v53 != 0 {
				return int32(0)
			} else {
				v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
				if v54 != 0 {
					v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v58 != l1 {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v92 = int32(0)
					} else {
						if v54 != int32(68) {
							if v52 <= int64(-2147483649) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v92 = int32(-2147483648)
							} else {
								if int64(2147483648) <= v52 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v92 = int32(2147483647)
								} else {
									v92 = base.I32_wrap_i64(v52)
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							if int64(0) < v52 {
								v92 = int32(2147483647)
							} else {
								v92 = int32(-2147483648)
							}
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v16
					v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
					if v56 == l1 {
						if v52 <= int64(-2147483649) {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
							v92 = int32(-2147483648)
						} else {
							if int64(2147483648) <= v52 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v92 = int32(2147483647)
							} else {
								v92 = base.I32_wrap_i64(v52)
							}
						}
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
						v92 = int32(0)
					}
				}
				m.G0 = v12 + int32(16)
				return v92
			}
		} else {
			v25 = F___cxa_guard_acquire(m, int32(27464524))
			mBase = m.M
			v28 = m.ExcPending
			if v28 != 0 {
				return int32(0)
			} else {
				if v25 == int32(0) {
					v52 = F_strtoll(m, l0, v12+int32(12), l3)
					mBase = m.M
					v53 = m.ExcPending
					if v53 != 0 {
						return int32(0)
					} else {
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
						if v54 != 0 {
							v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v58 != l1 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v92 = int32(0)
							} else {
								if v54 != int32(68) {
									if v52 <= int64(-2147483649) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v92 = int32(-2147483648)
									} else {
										if int64(2147483648) <= v52 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v92 = int32(2147483647)
										} else {
											v92 = base.I32_wrap_i64(v52)
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									if int64(0) < v52 {
										v92 = int32(2147483647)
									} else {
										v92 = int32(-2147483648)
									}
								}
							}
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v16
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
							if v56 == l1 {
								if v52 <= int64(-2147483649) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
									v92 = int32(-2147483648)
								} else {
									if int64(2147483648) <= v52 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v92 = int32(2147483647)
									} else {
										v92 = base.I32_wrap_i64(v52)
									}
								}
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
								v92 = int32(0)
							}
						}
						m.G0 = v12 + int32(16)
						return v92
					}
				} else {
					v32 = F___newlocale(m, int32(8796641))
					mBase = m.M
					v33 = m.ExcPending
					if v33 != 0 {
						v34 = int32(m.ExcTag)
						v35 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v12
						F___cxa_guard_abort(m, int32(27464524))
						mBase = m.M
						v40 = m.ExcPending
						if v40 != 0 {
						} else {
							{
								m.ExcTag = uint32(v34)
								m.ExcVals[0] = uint64(v35)
								m.ExcPending = 1
							}
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27464520, 0, 4))) = v32
						F___cxa_guard_release(m, int32(27464524))
						mBase = m.M
						v48 = m.ExcPending
						if v48 != 0 {
							return int32(0)
						} else {
							v52 = F_strtoll(m, l0, v12+int32(12), l3)
							mBase = m.M
							v53 = m.ExcPending
							if v53 != 0 {
								return int32(0)
							} else {
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4)))
								if v54 != 0 {
									v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									if v58 != l1 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v92 = int32(0)
									} else {
										if v54 != int32(68) {
											if v52 <= int64(-2147483649) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
												v92 = int32(-2147483648)
											} else {
												if int64(2147483648) <= v52 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
													v92 = int32(2147483647)
												} else {
													v92 = base.I32_wrap_i64(v52)
												}
											}
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											if int64(0) < v52 {
												v92 = int32(2147483647)
											} else {
												v92 = int32(-2147483648)
											}
										}
									}
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 4))) = v16
									v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 12, 4)))
									if v56 == l1 {
										if v52 <= int64(-2147483649) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
											v92 = int32(-2147483648)
										} else {
											if int64(2147483648) <= v52 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
												v92 = int32(2147483647)
											} else {
												v92 = base.I32_wrap_i64(v52)
											}
										}
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
										v92 = int32(0)
									}
								}
								m.G0 = v12 + int32(16)
								return v92
							}
						}
					}
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = int32(4)
		v92 = int32(0)
		m.G0 = v12 + int32(16)
		return v92
	}
}
func F__ZNSt3__23mapIP12dict_table_t20trx_mod_table_time_tNS_4lessIS2_EE12ut_allocatorINS_4pairIKS2_S3_EELb1EEE5eraseB8ne200100ENS_14__map_iteratorINS_15__tree_iteratorINS_12__value_typeIS2_S3_EEPNS_11__tree_nodeISF_PvEElEEEE(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v53 int32
	_ = v53
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v88 int32
	_ = v88
	var v89 int32
	_ = v89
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
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v113 int32
	_ = v113
	var v121 int32
	_ = v121
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v141 int32
	_ = v141
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v146 int32
	_ = v146
	var v148 int32
	_ = v148
	var v154 int32
	_ = v154
	var v156 int32
	_ = v156
	var v157 int32
	_ = v157
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v163 int32
	_ = v163
	var v164 int32
	_ = v164
	var v167 int32
	_ = v167
	var v168 int32
	_ = v168
	var v171 int32
	_ = v171
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v176 int32
	_ = v176
	var v178 int32
	_ = v178
	var v181 int32
	_ = v181
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v188 int32
	_ = v188
	var v190 int32
	_ = v190
	var v191 int32
	_ = v191
	var v194 int32
	_ = v194
	var v196 int32
	_ = v196
	var v204 int32
	_ = v204
	var v205 int32
	_ = v205
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v210 int32
	_ = v210
	var v213 int32
	_ = v213
	var v214 int32
	_ = v214
	var v215 int32
	_ = v215
	var v218 int32
	_ = v218
	var v220 int32
	_ = v220
	var v230 int32
	_ = v230
	var v232 int32
	_ = v232
	var v234 int32
	_ = v234
	var v235 int32
	_ = v235
	var v236 int32
	_ = v236
	var v239 int32
	_ = v239
	var v241 int32
	_ = v241
	var v247 int32
	_ = v247
	var v249 int32
	_ = v249
	var v250 int32
	_ = v250
	var v251 int32
	_ = v251
	var v254 int32
	_ = v254
	var v256 int32
	_ = v256
	var v259 int32
	_ = v259
	var v262 int32
	_ = v262
	var v263 int32
	_ = v263
	var v266 int32
	_ = v266
	var v268 int32
	_ = v268
	var v269 int32
	_ = v269
	var v274 int32
	_ = v274
	var v276 int32
	_ = v276
	var v279 int32
	_ = v279
	var v280 int32
	_ = v280
	var v281 int32
	_ = v281
	var v283 int32
	_ = v283
	var v285 int32
	_ = v285
	var v286 int32
	_ = v286
	var v289 int32
	_ = v289
	var v291 int32
	_ = v291
	var v299 int32
	_ = v299
	var v300 int32
	_ = v300
	var v301 int32
	_ = v301
	var v303 int32
	_ = v303
	var v305 int32
	_ = v305
	var v308 int32
	_ = v308
	var v309 int32
	_ = v309
	var v310 int32
	_ = v310
	var v313 int32
	_ = v313
	var v315 int32
	_ = v315
	var v321 int32
	_ = v321
	var v324 int32
	_ = v324
	var v326 int32
	_ = v326
	var v329 int32
	_ = v329
	var v331 int32
	_ = v331
	var v333 int32
	_ = v333
	var v334 int32
	_ = v334
	var v347 int32
	_ = v347
	var v351 int32
	_ = v351
	var v354 int64
	_ = v354
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v5 == int32(0) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l1 == v24 {
		goto L11
	} else {
		goto L12
	}
L2:
	;
	v10 = l1
	goto L5
L3:
	;
	goto L4
L4:
	;
	v18 = v5
	goto L8
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	if v10 != v13 {
		v10 = v12
		goto L5
	} else {
		goto L7
	}
L6:
	;
	v22 = v12
	goto L1
L7:
	;
	goto L6
L8:
	;
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	if v19 != 0 {
		v18 = v19
		goto L8
	} else {
		goto L10
	}
L9:
	;
	v22 = v18
	goto L1
L10:
	;
	goto L9
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v22
	goto L13
L12:
	;
	goto L13
L13:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v27 - int32(1)
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v38 != 0 {
		goto L17
	} else {
		goto L18
	}
L14:
	;
	if l1 == int32(0) {
		goto L149
	} else {
		goto L150
	}
L15:
	;
	v83 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4)))
	if v83 == v76 {
		goto L26
	} else {
		goto L27
	}
L16:
	;
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 8, 4))) = v71
	v76 = v65
	v77 = v71
	v78 = v67
	v82 = int32(0)
	goto L15
L17:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v39 == int32(0) {
		v65 = l1
		v67 = v38
		goto L16
	} else {
		goto L20
	}
L18:
	;
	v53 = l1
	goto L19
L19:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 4, 4)))
	if v59 != 0 {
		v65 = v53
		v67 = v59
		goto L16
	} else {
		goto L24
	}
L20:
	;
	v45 = v39
	goto L21
L21:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 0, 4)))
	if v50 != 0 {
		v45 = v50
		goto L21
	} else {
		goto L23
	}
L22:
	;
	v53 = v45
	goto L19
L23:
	;
	goto L22
L24:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 8, 4)))
	v76 = v53
	v77 = v60
	v78 = int32(0)
	v82 = int32(1)
	goto L15
L25:
	;
	v95 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))))
	if l1 != v76 {
		goto L32
	} else {
		goto L33
	}
L26:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 0, 4))) = v78
	if v31 == v76 {
		goto L29
	} else {
		goto L30
	}
L27:
	;
	goto L28
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 4, 4))) = v78
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v91)), 0, 4)))
	v93 = v31
	v94 = v92
	goto L25
L29:
	;
	v93 = v78
	v94 = int32(0)
	goto L25
L30:
	;
	goto L31
L31:
	;
	v88 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4)))
	v89 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v88)), 4, 4)))
	v93 = v31
	v94 = v89
	goto L25
L32:
	;
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 8, 4))) = v97
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4)))
	if v99 == l1 {
		goto L36
	} else {
		goto L37
	}
L33:
	;
	v113 = v93
	goto L34
L34:
	;
	if v113 == int32(0) {
		goto L45
	} else {
		goto L46
	}
L35:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4))) = v103
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v103)), 8, 4))) = v76
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 4, 4))) = v106
	if v106 != 0 {
		goto L39
	} else {
		goto L40
	}
L36:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 0, 4))) = v76
	goto L35
L37:
	;
	goto L38
L38:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v97)), 4, 4))) = v76
	goto L35
L39:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4))) = v76
	goto L41
L40:
	;
	goto L41
L41:
	;
	v109 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 12, 1))) = uint8(v109)
	if v93 == l1 {
		goto L42
	} else {
		goto L43
	}
L42:
	;
	v112 = v76
	goto L44
L43:
	;
	v112 = v93
	goto L44
L44:
	;
	v113 = v112
	goto L34
L45:
	;
	goto L14
L46:
	;
	if v95&int32(1) == int32(0) {
		goto L45
	} else {
		goto L47
	}
L47:
	;
	if v82 != 0 {
		goto L48
	} else {
		goto L49
	}
L48:
	;
	v121 = v113
	v124 = v94
	goto L51
L49:
	;
	goto L50
L50:
	;
	v334 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v78)), 12, 1))) = uint8(v334)
	goto L45
L51:
	;
	v129 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 1))))
	v130 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v131 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 0, 4)))
	if v131 != v124 {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	v326 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v324)), 8, 4)))
	v329 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326)), 0, 4)))
	if v324 == v329 {
		goto L145
	} else {
		goto L146
	}
L54:
	;
	if v129&int32(1) == int32(0) {
		goto L57
	} else {
		goto L58
	}
L55:
	;
	goto L56
L56:
	;
	if v129&int32(1) == int32(0) {
		goto L102
	} else {
		goto L103
	}
L57:
	;
	v137 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 1))) = uint8(v137)
	v139 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 1))) = uint8(v139)
	v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4)))
	v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 4, 4))) = v143
	if v143 != 0 {
		goto L60
	} else {
		goto L61
	}
L58:
	;
	v158 = v121
	v161 = v124
	goto L59
L59:
	;
	v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	if v163 != 0 {
		goto L74
	} else {
		goto L75
	}
L60:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v143)), 8, 4))) = v141
	goto L62
L61:
	;
	goto L62
L62:
	;
	v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4))) = v146
	v148 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4)))
	if v148 == v141 {
		goto L64
	} else {
		goto L65
	}
L63:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 0, 4))) = v141
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v141)), 8, 4))) = v142
	v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 0, 4)))
	if v121 == v154 {
		goto L67
	} else {
		goto L68
	}
L64:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 0, 4))) = v142
	goto L63
L65:
	;
	goto L66
L66:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 4, 4))) = v142
	goto L63
L67:
	;
	v156 = v124
	goto L69
L68:
	;
	v156 = v121
	goto L69
L69:
	;
	v157 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v154)), 4, 4)))
	v158 = v156
	v161 = v157
	goto L59
L70:
	;
	v205 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4)))
	v206 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 12, 1))) = uint8(v206)
	v208 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v205)), 12, 1))) = uint8(v208)
	v210 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 4, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v210)), 12, 1))) = uint8(v208)
	v213 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v204)), 8, 4)))
	v214 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4)))
	v215 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 4, 4))) = v215
	if v215 != 0 {
		goto L95
	} else {
		goto L96
	}
L71:
	;
	v186 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 1))) = uint8(v186)
	v188 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 1))) = uint8(v188)
	v190 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4)))
	v191 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 0, 4))) = v191
	if v191 != 0 {
		goto L88
	} else {
		goto L89
	}
L72:
	;
	v182 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v181)), 12, 1))))
	if v182 == int32(1) {
		goto L71
	} else {
		goto L87
	}
L73:
	;
	v178 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	if v178 == int32(0) {
		goto L71
	} else {
		goto L86
	}
L74:
	;
	v164 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v163)), 12, 1))))
	if v164 != int32(1) {
		goto L73
	} else {
		goto L77
	}
L75:
	;
	goto L76
L76:
	;
	v167 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 4, 4)))
	if v167 != 0 {
		goto L78
	} else {
		goto L79
	}
L77:
	;
	goto L76
L78:
	;
	v168 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v167)), 12, 1))))
	if v168 != int32(1) {
		v181 = v167
		goto L72
	} else {
		goto L81
	}
L79:
	;
	goto L80
L80:
	;
	v171 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 12, 1))) = uint8(v171)
	v173 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	if v158 != v173 {
		goto L82
	} else {
		goto L83
	}
L81:
	;
	goto L80
L82:
	;
	v175 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 1))))
	if v175 != 0 {
		v321 = v158
		v324 = v173
		goto L53
	} else {
		goto L85
	}
L83:
	;
	goto L84
L84:
	;
	v176 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v173)), 12, 1))) = uint8(v176)
	goto L14
L85:
	;
	goto L84
L86:
	;
	v181 = v178
	goto L72
L87:
	;
	v204 = v161
	goto L70
L88:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v191)), 8, 4))) = v161
	goto L90
L89:
	;
	goto L90
L90:
	;
	v194 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 8, 4))) = v194
	v196 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4)))
	if v196 == v161 {
		goto L92
	} else {
		goto L93
	}
L91:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v190)), 4, 4))) = v161
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v161)), 8, 4))) = v190
	v204 = v190
	goto L70
L92:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 0, 4))) = v190
	goto L91
L93:
	;
	goto L94
L94:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v194)), 4, 4))) = v190
	goto L91
L95:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v215)), 8, 4))) = v213
	goto L97
L96:
	;
	goto L97
L97:
	;
	v218 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 8, 4))) = v218
	v220 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4)))
	if v220 == v213 {
		goto L99
	} else {
		goto L100
	}
L98:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v214)), 0, 4))) = v213
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v213)), 8, 4))) = v214
	goto L14
L99:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 0, 4))) = v214
	goto L98
L100:
	;
	goto L101
L101:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v218)), 4, 4))) = v214
	goto L98
L102:
	;
	v230 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 12, 1))) = uint8(v230)
	v232 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v130)), 12, 1))) = uint8(v232)
	v234 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 8, 4)))
	v235 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4)))
	v236 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 0, 4))) = v236
	if v236 != 0 {
		goto L105
	} else {
		goto L106
	}
L103:
	;
	v251 = v121
	v254 = v124
	goto L104
L104:
	;
	v256 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 0, 4)))
	if v256 == int32(0) {
		goto L116
	} else {
		goto L117
	}
L105:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v236)), 8, 4))) = v234
	goto L107
L106:
	;
	goto L107
L107:
	;
	v239 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 8, 4))) = v239
	v241 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4)))
	if v241 == v234 {
		goto L109
	} else {
		goto L110
	}
L108:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v235)), 4, 4))) = v234
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v234)), 8, 4))) = v235
	v247 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v124)), 4, 4)))
	if v121 == v247 {
		goto L112
	} else {
		goto L113
	}
L109:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 0, 4))) = v235
	goto L108
L110:
	;
	goto L111
L111:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v239)), 4, 4))) = v235
	goto L108
L112:
	;
	v249 = v124
	goto L114
L113:
	;
	v249 = v121
	goto L114
L114:
	;
	v250 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v247)), 0, 4)))
	v251 = v249
	v254 = v250
	goto L104
L115:
	;
	v300 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4)))
	v301 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 12, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 12, 1))) = uint8(v301)
	v303 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v300)), 12, 1))) = uint8(v303)
	v305 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 0, 4)))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v305)), 12, 1))) = uint8(v303)
	v308 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v299)), 8, 4)))
	v309 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4)))
	v310 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 0, 4))) = v310
	if v310 != 0 {
		goto L138
	} else {
		goto L139
	}
L116:
	;
	v262 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	if v262 != 0 {
		goto L120
	} else {
		goto L121
	}
L117:
	;
	v259 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 1))))
	if v259 == int32(1) {
		goto L116
	} else {
		goto L118
	}
L118:
	;
	v299 = v254
	goto L115
L119:
	;
	if v256 != 0 {
		goto L125
	} else {
		goto L126
	}
L120:
	;
	v263 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v262)), 12, 1))))
	if v263 != int32(1) {
		goto L119
	} else {
		goto L123
	}
L121:
	;
	goto L122
L122:
	;
	v266 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 12, 1))) = uint8(v266)
	v268 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
	v269 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 12, 1))))
	if base.B2i32(v269 == int32(1))&base.B2i32(v251 != v268) != 0 {
		v321 = v251
		v324 = v268
		goto L53
	} else {
		goto L124
	}
L123:
	;
	goto L122
L124:
	;
	v274 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v268)), 12, 1))) = uint8(v274)
	goto L14
L125:
	;
	v276 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v256)), 12, 1))))
	if v276 != int32(1) {
		goto L128
	} else {
		goto L129
	}
L126:
	;
	v280 = v262
	goto L127
L127:
	;
	v281 = int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v280)), 12, 1))) = uint8(v281)
	v283 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 12, 1))) = uint8(v283)
	v285 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	v286 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4))) = v286
	if v286 != 0 {
		goto L131
	} else {
		goto L132
	}
L128:
	;
	v299 = v254
	goto L115
L129:
	;
	goto L130
L130:
	;
	v279 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 4, 4)))
	v280 = v279
	goto L127
L131:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v286)), 8, 4))) = v254
	goto L133
L132:
	;
	goto L133
L133:
	;
	v289 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 8, 4))) = v289
	v291 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4)))
	if v291 == v254 {
		goto L135
	} else {
		goto L136
	}
L134:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v285)), 0, 4))) = v254
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v254)), 8, 4))) = v285
	v299 = v285
	goto L115
L135:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 0, 4))) = v285
	goto L134
L136:
	;
	goto L137
L137:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v289)), 4, 4))) = v285
	goto L134
L138:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v310)), 8, 4))) = v308
	goto L140
L139:
	;
	goto L140
L140:
	;
	v313 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 8, 4))) = v313
	v315 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4)))
	if v315 == v308 {
		goto L142
	} else {
		goto L143
	}
L141:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v309)), 4, 4))) = v308
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v308)), 8, 4))) = v309
	goto L14
L142:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 0, 4))) = v309
	goto L141
L143:
	;
	goto L144
L144:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v313)), 4, 4))) = v309
	goto L141
L145:
	;
	v331 = int32(4)
	goto L147
L146:
	;
	v331 = int32(0)
	goto L147
L147:
	;
	v333 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v326+v331)), 0, 4)))
	v121 = v321
	v124 = v333
	goto L51
L148:
	;
	return
L149:
	;
	F_dlfree(m, l1)
	mBase = m.M
	goto L148
L150:
	;
	v347 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
	if v347 == int32(0) {
		goto L149
	} else {
		goto L151
	}
L151:
	;
	v351 = F_malloc_usable_size(m, l1)
	mBase = m.M
	v354 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v351))
	goto L149
}
func F__ZNSt3__24stolERKNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int64
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	v4 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(16)
	m.G0 = v7
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 1))) = uint8(v4)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = int32(1819243635)
	v13 = int32(4)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 15, 1))) = uint8(v13)
	v17 = F__ZNSt3__212_GLOBAL__N_117as_integer_helperIlNS_12basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEEEPFlPKwPPwiEEET_RKNS2_IcNS3_IcEENS5_IcEEEERKT0_PmiT1_(m, v7+int32(4), l0, l1, l2)
	mBase = m.M
	v18 = m.ExcPending
	if v18 != 0 {
		v19 = int32(m.ExcTag)
		v20 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		v24 = v7 + int32(4)
		v25 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 11, 1))))
		if v25 < int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 8, 4)))
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 4)))
			F___wrap_free(m, v29)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v19)
			m.ExcVals[0] = uint64(v20)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v35 = v7 + int32(4)
		v36 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 11, 1))))
		if v36 < int32(0) {
			v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 8, 4)))
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 0, 4)))
			F___wrap_free(m, v40)
			mBase = m.M
		} else {
		}
		m.G0 = v7 + int32(16)
		return v17
	}
}
func F__ZNSt3__25alignEmmRPvRm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	if base.Ui32(v8) < base.Ui32(l1) {
		v26 = int32(0)
	} else {
		v10 = int32(0)
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v17 = (v11 + l0 - int32(1)) & (v10 - l0)
		v18 = v17 - v11
		if base.Ui32(v8-l1) < base.Ui32(v18) {
			v26 = v10
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v17
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v8 - v18
			v26 = v17
		}
	}
	return v26
}
func F__ZNSt3__25ctypeIcE13classic_tableEv(m *base.Module) int32 {
	return int32(16502304)
}
func F__ZNSt3__25mutex8try_lockEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v35 int32
	_ = v35
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v84 int32
	_ = v84
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v98 int32
	_ = v98
	var v101 int32
	_ = v101
	var v110 int32
	_ = v110
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v117 int32
	_ = v117
	var v120 int32
	_ = v120
	var v126 int32
	_ = v126
	var v138 int32
	_ = v138
	var v144 int32
	_ = v144
	var v151 int32
	_ = v151
	v10 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v10&int32(15) == int32(0) {
		v16 = int32(10)
		v18 = base.AtomicRmwCmpxchg32(m, l0, int32(4), int32(0), v16)
		v151 = v18 & v16
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		v24 = v22 & int32(1073741823)
		v25 = m.G1
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25+int32(4))), 0, 4)))
		v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 20, 4)))
		if v24 != v29 {
			v54 = int32(56)
			if v24 == int32(1073741822) {
				v138 = v54
				v144 = v138
			} else {
				if v24 == int32(0) {
					if v22 == int32(0) {
						if v21&int32(128) != 0 {
							v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
							if v66 == int32(0) {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(-12)
							} else {
							}
							v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = l0 + int32(16)
							if v71 != 0 {
								v77 = v29 | int32(-2147483648)
							} else {
								v77 = v29
							}
							v79 = v77
						} else {
							v79 = v29
						}
						v84 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v22, v79|v22&int32(1073741824))
						if v22 != v84 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
							v88 = int32(12)
							if v21&v88 == v88 {
								v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v92 != 0 {
									v138 = v54
									v144 = v138
								} else {
									v144 = int32(10)
								}
							} else {
								v144 = int32(10)
							}
						} else {
							if v21&int32(8) == int32(0) {
								v111 = v22
								v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
								v117 = v28 + int32(72)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
								v120 = l0 + int32(16)
								if v114 != v117 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
								} else {
								}
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
								v126 = int32(0)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
								if v111 == v126 {
									v138 = v126
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
									v138 = int32(62)
								}
								v144 = v138
							} else {
								v98 = v22
								v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								if v101 == int32(0) {
									v111 = v98
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
									v117 = v28 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
									v120 = l0 + int32(16)
									if v114 != v117 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
									v126 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
									if v111 == v126 {
										v138 = v126
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
										v138 = int32(62)
									}
									v144 = v138
								} else {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
									if v21&int32(4) != 0 {
										v110 = int32(56)
									} else {
										v110 = int32(10)
									}
									v144 = v110
								}
							}
						}
					} else {
						if v21&int32(4) != 0 {
							if v21&int32(128) != 0 {
								v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
								if v66 == int32(0) {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(-12)
								} else {
								}
								v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = l0 + int32(16)
								if v71 != 0 {
									v77 = v29 | int32(-2147483648)
								} else {
									v77 = v29
								}
								v79 = v77
							} else {
								v79 = v29
							}
							v84 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v22, v79|v22&int32(1073741824))
							if v22 != v84 {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
								v88 = int32(12)
								if v21&v88 == v88 {
									v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v92 != 0 {
										v138 = v54
										v144 = v138
									} else {
										v144 = int32(10)
									}
								} else {
									v144 = int32(10)
								}
							} else {
								if v21&int32(8) == int32(0) {
									v111 = v22
									v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
									v117 = v28 + int32(72)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
									v120 = l0 + int32(16)
									if v114 != v117 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
									} else {
									}
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
									v126 = int32(0)
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
									if v111 == v126 {
										v138 = v126
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
										v138 = int32(62)
									}
									v144 = v138
								} else {
									v98 = v22
									v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									if v101 == int32(0) {
										v111 = v98
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
										v117 = v28 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
										v120 = l0 + int32(16)
										if v114 != v117 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
										v126 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
										if v111 == v126 {
											v138 = v126
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
											v138 = int32(62)
										}
										v144 = v138
									} else {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
										if v21&int32(4) != 0 {
											v110 = int32(56)
										} else {
											v110 = int32(10)
										}
										v144 = v110
									}
								}
							}
						} else {
							v144 = int32(10)
						}
					}
				} else {
					v144 = int32(10)
				}
			}
		} else {
			if v21&int32(8) == int32(0) {
				if v21&int32(3) != int32(1) {
					v54 = int32(56)
					if v24 == int32(1073741822) {
						v138 = v54
						v144 = v138
					} else {
						if v24 == int32(0) {
							if v22 == int32(0) {
								if v21&int32(128) != 0 {
									v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
									if v66 == int32(0) {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(-12)
									} else {
									}
									v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = l0 + int32(16)
									if v71 != 0 {
										v77 = v29 | int32(-2147483648)
									} else {
										v77 = v29
									}
									v79 = v77
								} else {
									v79 = v29
								}
								v84 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v22, v79|v22&int32(1073741824))
								if v22 != v84 {
									*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
									v88 = int32(12)
									if v21&v88 == v88 {
										v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v92 != 0 {
											v138 = v54
											v144 = v138
										} else {
											v144 = int32(10)
										}
									} else {
										v144 = int32(10)
									}
								} else {
									if v21&int32(8) == int32(0) {
										v111 = v22
										v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
										v117 = v28 + int32(72)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
										v120 = l0 + int32(16)
										if v114 != v117 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
										} else {
										}
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
										v126 = int32(0)
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
										if v111 == v126 {
											v138 = v126
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
											v138 = int32(62)
										}
										v144 = v138
									} else {
										v98 = v22
										v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										if v101 == int32(0) {
											v111 = v98
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
											v117 = v28 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
											v120 = l0 + int32(16)
											if v114 != v117 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
											v126 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
											if v111 == v126 {
												v138 = v126
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v138 = int32(62)
											}
											v144 = v138
										} else {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
											if v21&int32(4) != 0 {
												v110 = int32(56)
											} else {
												v110 = int32(10)
											}
											v144 = v110
										}
									}
								}
							} else {
								if v21&int32(4) != 0 {
									if v21&int32(128) != 0 {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
										if v66 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(-12)
										} else {
										}
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = l0 + int32(16)
										if v71 != 0 {
											v77 = v29 | int32(-2147483648)
										} else {
											v77 = v29
										}
										v79 = v77
									} else {
										v79 = v29
									}
									v84 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v22, v79|v22&int32(1073741824))
									if v22 != v84 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
										v88 = int32(12)
										if v21&v88 == v88 {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v92 != 0 {
												v138 = v54
												v144 = v138
											} else {
												v144 = int32(10)
											}
										} else {
											v144 = int32(10)
										}
									} else {
										if v21&int32(8) == int32(0) {
											v111 = v22
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
											v117 = v28 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
											v120 = l0 + int32(16)
											if v114 != v117 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
											v126 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
											if v111 == v126 {
												v138 = v126
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v138 = int32(62)
											}
											v144 = v138
										} else {
											v98 = v22
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v101 == int32(0) {
												v111 = v98
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
												v117 = v28 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
												v120 = l0 + int32(16)
												if v114 != v117 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
												v126 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
												if v111 == v126 {
													v138 = v126
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v138 = int32(62)
												}
												v144 = v138
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
												if v21&int32(4) != 0 {
													v110 = int32(56)
												} else {
													v110 = int32(10)
												}
												v144 = v110
											}
										}
									}
								} else {
									v144 = int32(10)
								}
							}
						} else {
							v144 = int32(10)
						}
					}
				} else {
					v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
					if base.Ui32(int32(2147483646)) < base.Ui32(v47) {
						v138 = int32(6)
						v144 = v138
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v47 + int32(1)
						v144 = int32(0)
					}
				}
			} else {
				v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
				if int32(0) <= v35 {
					if v21&int32(3) != int32(1) {
						v54 = int32(56)
						if v24 == int32(1073741822) {
							v138 = v54
							v144 = v138
						} else {
							if v24 == int32(0) {
								if v22 == int32(0) {
									if v21&int32(128) != 0 {
										v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
										if v66 == int32(0) {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(-12)
										} else {
										}
										v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = l0 + int32(16)
										if v71 != 0 {
											v77 = v29 | int32(-2147483648)
										} else {
											v77 = v29
										}
										v79 = v77
									} else {
										v79 = v29
									}
									v84 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v22, v79|v22&int32(1073741824))
									if v22 != v84 {
										*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
										v88 = int32(12)
										if v21&v88 == v88 {
											v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v92 != 0 {
												v138 = v54
												v144 = v138
											} else {
												v144 = int32(10)
											}
										} else {
											v144 = int32(10)
										}
									} else {
										if v21&int32(8) == int32(0) {
											v111 = v22
											v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
											v117 = v28 + int32(72)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
											v120 = l0 + int32(16)
											if v114 != v117 {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
											} else {
											}
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
											v126 = int32(0)
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
											if v111 == v126 {
												v138 = v126
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
												v138 = int32(62)
											}
											v144 = v138
										} else {
											v98 = v22
											v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											if v101 == int32(0) {
												v111 = v98
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
												v117 = v28 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
												v120 = l0 + int32(16)
												if v114 != v117 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
												v126 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
												if v111 == v126 {
													v138 = v126
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v138 = int32(62)
												}
												v144 = v138
											} else {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
												if v21&int32(4) != 0 {
													v110 = int32(56)
												} else {
													v110 = int32(10)
												}
												v144 = v110
											}
										}
									}
								} else {
									if v21&int32(4) != 0 {
										if v21&int32(128) != 0 {
											v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4)))
											if v66 == int32(0) {
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 76, 4))) = int32(-12)
											} else {
											}
											v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = l0 + int32(16)
											if v71 != 0 {
												v77 = v29 | int32(-2147483648)
											} else {
												v77 = v29
											}
											v79 = v77
										} else {
											v79 = v29
										}
										v84 = base.AtomicRmwCmpxchg32(m, l0, int32(4), v22, v79|v22&int32(1073741824))
										if v22 != v84 {
											*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
											v88 = int32(12)
											if v21&v88 == v88 {
												v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v92 != 0 {
													v138 = v54
													v144 = v138
												} else {
													v144 = int32(10)
												}
											} else {
												v144 = int32(10)
											}
										} else {
											if v21&int32(8) == int32(0) {
												v111 = v22
												v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
												v117 = v28 + int32(72)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
												v120 = l0 + int32(16)
												if v114 != v117 {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
												} else {
												}
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
												v126 = int32(0)
												*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
												if v111 == v126 {
													v138 = v126
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
													v138 = int32(62)
												}
												v144 = v138
											} else {
												v98 = v22
												v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
												if v101 == int32(0) {
													v111 = v98
													v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
													v117 = v28 + int32(72)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
													v120 = l0 + int32(16)
													if v114 != v117 {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
													} else {
													}
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
													v126 = int32(0)
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
													if v111 == v126 {
														v138 = v126
													} else {
														*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
														v138 = int32(62)
													}
													v144 = v138
												} else {
													*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
													if v21&int32(4) != 0 {
														v110 = int32(56)
													} else {
														v110 = int32(10)
													}
													v144 = v110
												}
											}
										}
									} else {
										v144 = int32(10)
									}
								}
							} else {
								v144 = int32(10)
							}
						}
					} else {
						v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
						if base.Ui32(int32(2147483646)) < base.Ui32(v47) {
							v138 = int32(6)
							v144 = v138
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = v47 + int32(1)
							v144 = int32(0)
						}
					}
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
					v98 = v22 & int32(1073741824)
					v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
					if v101 == int32(0) {
						v111 = v98
						v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = v114
						v117 = v28 + int32(72)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v117
						v120 = l0 + int32(16)
						if v114 != v117 {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114-int32(4))), 0, 4))) = v120
						} else {
						}
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 72, 4))) = v120
						v126 = int32(0)
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = v126
						if v111 == v126 {
							v138 = v126
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = int32(0)
							v138 = int32(62)
						}
						v144 = v138
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 80, 4))) = int32(0)
						if v21&int32(4) != 0 {
							v110 = int32(56)
						} else {
							v110 = int32(10)
						}
						v144 = v110
					}
				}
			}
		}
		v151 = v144
	}
	return base.B2i32(v151 == int32(0))
}
func F__ZNSt3__25mutexD2Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	return l0
}
func F__ZNSt3__25stoulERKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEPmi(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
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
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v53 int32
	_ = v53
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v78 int32
	_ = v78
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v91 int64
	_ = v91
	var v93 int32
	_ = v93
	var v98 int64
	_ = v98
	var v100 int32
	_ = v100
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v109 int32
	_ = v109
	var v110 int64
	_ = v110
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
	var v124 int32
	_ = v124
	var v125 int32
	_ = v125
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v134 int32
	_ = v134
	var v149 int32
	_ = v149
	var v150 int32
	_ = v150
	var v151 int32
	_ = v151
	var v159 int32
	_ = v159
	var v163 int32
	_ = v163
	var v166 int32
	_ = v166
	var v168 int32
	_ = v168
	var v170 int32
	_ = v170
	var v172 int64
	_ = v172
	var v174 int32
	_ = v174
	var v179 int64
	_ = v179
	var v181 int32
	_ = v181
	var v184 int32
	_ = v184
	var v187 int32
	_ = v187
	var v189 int32
	_ = v189
	var v190 int32
	_ = v190
	var v191 int64
	_ = v191
	var v195 int32
	_ = v195
	var v196 int32
	_ = v196
	var v199 int32
	_ = v199
	var v200 int32
	_ = v200
	var v209 int32
	_ = v209
	var v210 int64
	_ = v210
	var v213 int32
	_ = v213
	var v216 int32
	_ = v216
	var v217 int32
	_ = v217
	var v224 int32
	_ = v224
	var v227 int32
	_ = v227
	var v228 int32
	_ = v228
	v4 = int32(0)
	v8 = m.G0
	v10 = v8 - int32(32)
	m.G0 = v10
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, 8573358, 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(4))), 0, 1))) = uint8(v15)
	v17 = int32(5)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))) = uint8(v17)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 5, 1))) = uint8(v4)
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 8573354, 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4))) = v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v4
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 11, 1))))
	if v27 < v4 {
		v30 = v26
	} else {
		v30 = l0
	}
	v31 = m.G1
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = int32(0)
	v37 = F_strtoul(m, v30, v10+int32(12), l2)
	mBase = m.M
	v38 = m.ExcPending
	if v38 != 0 {
		v209 = int32(m.ExcTag)
		v210 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v10
		v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
		if v213 < int32(0) {
			v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
			v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
			F___wrap_free(m, v217)
			mBase = m.M
		} else {
		}
		{
			m.ExcTag = uint32(v209)
			m.ExcVals[0] = uint64(v210)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4))) = v32
		if v39 == int32(68) {
			v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			v44 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
			if v44 < int32(0) {
				v47 = v43
			} else {
				v47 = v44
			}
			v49 = v47 + int32(14)
			if base.Ui32(int32(2147483640)) <= base.Ui32(v49) {
				F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
				mBase = m.M
				v53 = m.ExcPending
				if v53 != 0 {
					v209 = int32(m.ExcTag)
					v210 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v10
					v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
					if v213 < int32(0) {
						v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
						v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						F___wrap_free(m, v217)
						mBase = m.M
					} else {
					}
					{
						m.ExcTag = uint32(v209)
						m.ExcVals[0] = uint64(v210)
						m.ExcPending = 1
					}
					return int32(0)
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				if base.Ui32(v49) <= base.Ui32(int32(10)) {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4))) = int32(0)
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))) = uint8(v49)
					v78 = v10 + int32(16)
					if v47 == int32(0) {
						v87 = v78
					} else {
						v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
						if v44 < int32(0) {
							v85 = v82
						} else {
							v85 = v10
						}
						base.MemoryCopy(m, v78, v85, v47)
						v87 = v78
					}
					v89 = v47 + v87
					v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v91
					v93 = int32(0)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 14, 1))) = uint8(v93)
					v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(6))), 0, 8))) = v98
					v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
					v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
					if v103 < int32(0) {
						v106 = v100
					} else {
						v106 = v10 + int32(16)
					}
					F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v106)
					mBase = m.M
					v108 = m.ExcPending
					if v108 != 0 {
						v109 = int32(m.ExcTag)
						v110 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v114 = v10 + int32(16)
						v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 11, 1))))
						if v115 < int32(0) {
							v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
							v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
							F___wrap_free(m, v119)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v109)
							m.ExcVals[0] = uint64(v110)
							m.ExcPending = 1
						}
						v209 = int32(m.ExcTag)
						v210 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
						if v213 < int32(0) {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							F___wrap_free(m, v217)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v209)
							m.ExcVals[0] = uint64(v210)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					v68 = v49 | int32(7) + int32(1)
					v69 = F__Znwm(m, v68)
					mBase = m.M
					v70 = m.ExcPending
					if v70 != 0 {
						v209 = int32(m.ExcTag)
						v210 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
						if v213 < int32(0) {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							F___wrap_free(m, v217)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v209)
							m.ExcVals[0] = uint64(v210)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v49
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v69
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v68 | int32(-2147483648)
						if v47 == int32(0) {
							v87 = v69
						} else {
							v78 = v69
							if v47 == int32(0) {
								v87 = v78
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								if v44 < int32(0) {
									v85 = v82
								} else {
									v85 = v10
								}
								base.MemoryCopy(m, v78, v85, v47)
								v87 = v78
							}
						}
						v89 = v47 + v87
						v91 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652406, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 0, 8))) = v91
						v93 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89)), 14, 1))) = uint8(v93)
						v98 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8652412, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89+int32(6))), 0, 8))) = v98
						v100 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v103 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
						if v103 < int32(0) {
							v106 = v100
						} else {
							v106 = v10 + int32(16)
						}
						F__ZNSt3__220__throw_out_of_rangeB8ne200100EPKc(m, v106)
						mBase = m.M
						v108 = m.ExcPending
						if v108 != 0 {
							v109 = int32(m.ExcTag)
							v110 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v114 = v10 + int32(16)
							v115 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 11, 1))))
							if v115 < int32(0) {
								v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 8, 4)))
								v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v114)), 0, 4)))
								F___wrap_free(m, v119)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v109)
								m.ExcVals[0] = uint64(v110)
								m.ExcPending = 1
							}
							v209 = int32(m.ExcTag)
							v210 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
							if v213 < int32(0) {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								F___wrap_free(m, v217)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v209)
								m.ExcVals[0] = uint64(v210)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				}
			}
		} else {
			v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			if v122 != v30 {
				if l1 != 0 {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v122 - v30
				} else {
				}
				v224 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
				if v224 < int32(0) {
					v227 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
					v228 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
					F___wrap_free(m, v228)
					mBase = m.M
				} else {
				}
				m.G0 = v10 + int32(32)
				return v37
			} else {
				v124 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
				v125 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
				if v125 < int32(0) {
					v128 = v124
				} else {
					v128 = v125
				}
				v130 = v128 + int32(15)
				if base.Ui32(int32(2147483640)) <= base.Ui32(v130) {
					F__ZNSt3__212basic_stringIwNS_11char_traitsIwEENS_9allocatorIwEEE20__throw_length_errorB8ne200100Ev(m)
					mBase = m.M
					v134 = m.ExcPending
					if v134 != 0 {
						v209 = int32(m.ExcTag)
						v210 = int64(m.ExcVals[0])
						m.ExcPending = 0
						m.G0 = v10
						v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
						if v213 < int32(0) {
							v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
							v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							F___wrap_free(m, v217)
							mBase = m.M
						} else {
						}
						{
							m.ExcTag = uint32(v209)
							m.ExcVals[0] = uint64(v210)
							m.ExcPending = 1
						}
						return int32(0)
					} else {
						base.Wasm_trap_unreachable()
						for {
						}
					}
				} else {
					if base.Ui32(v130) <= base.Ui32(int32(10)) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(24))), 0, 4))) = int32(0)
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 8))) = int64(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))) = uint8(v130)
						v159 = v10 + int32(16)
						if v128 == int32(0) {
							v168 = v159
						} else {
							v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
							if v125 < int32(0) {
								v166 = v163
							} else {
								v166 = v10
							}
							base.MemoryCopy(m, v159, v166, v128)
							v168 = v159
						}
						v170 = v128 + v168
						v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v172
						v174 = int32(0)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 15, 1))) = uint8(v174)
						v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(7))), 0, 8))) = v179
						v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
						v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
						if v184 < int32(0) {
							v187 = v181
						} else {
							v187 = v10 + int32(16)
						}
						F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v187)
						mBase = m.M
						v189 = m.ExcPending
						if v189 != 0 {
							v190 = int32(m.ExcTag)
							v191 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v195 = v10 + int32(16)
							v196 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))))
							if v196 < int32(0) {
								v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
								v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
								F___wrap_free(m, v200)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v190)
								m.ExcVals[0] = uint64(v191)
								m.ExcPending = 1
							}
							v209 = int32(m.ExcTag)
							v210 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
							if v213 < int32(0) {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								F___wrap_free(m, v217)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v209)
								m.ExcVals[0] = uint64(v210)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					} else {
						v149 = v130 | int32(7) + int32(1)
						v150 = F__Znwm(m, v149)
						mBase = m.M
						v151 = m.ExcPending
						if v151 != 0 {
							v209 = int32(m.ExcTag)
							v210 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v10
							v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
							if v213 < int32(0) {
								v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
								v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
								F___wrap_free(m, v217)
								mBase = m.M
							} else {
							}
							{
								m.ExcTag = uint32(v209)
								m.ExcVals[0] = uint64(v210)
								m.ExcPending = 1
							}
							return int32(0)
						} else {
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 20, 4))) = v130
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4))) = v150
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 24, 4))) = v149 | int32(-2147483648)
							if v128 == int32(0) {
								v168 = v150
							} else {
								v159 = v150
								if v128 == int32(0) {
									v168 = v159
								} else {
									v163 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									if v125 < int32(0) {
										v166 = v163
									} else {
										v166 = v10
									}
									base.MemoryCopy(m, v159, v166, v128)
									v168 = v159
								}
							}
							v170 = v128 + v168
							v172 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559985, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 0, 8))) = v172
							v174 = int32(0)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170)), 15, 1))) = uint8(v174)
							v179 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 8559992, 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v170+int32(7))), 0, 8))) = v179
							v181 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 16, 4)))
							v184 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 27, 1))))
							if v184 < int32(0) {
								v187 = v181
							} else {
								v187 = v10 + int32(16)
							}
							F__ZNSt3__224__throw_invalid_argumentB8ne200100EPKc(m, v187)
							mBase = m.M
							v189 = m.ExcPending
							if v189 != 0 {
								v190 = int32(m.ExcTag)
								v191 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v195 = v10 + int32(16)
								v196 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 11, 1))))
								if v196 < int32(0) {
									v199 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 8, 4)))
									v200 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v195)), 0, 4)))
									F___wrap_free(m, v200)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v190)
									m.ExcVals[0] = uint64(v191)
									m.ExcPending = 1
								}
								v209 = int32(m.ExcTag)
								v210 = int64(m.ExcVals[0])
								m.ExcPending = 0
								m.G0 = v10
								v213 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 11, 1))))
								if v213 < int32(0) {
									v216 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 8, 4)))
									v217 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 4)))
									F___wrap_free(m, v217)
									mBase = m.M
								} else {
								}
								{
									m.ExcTag = uint32(v209)
									m.ExcVals[0] = uint64(v210)
									m.ExcPending = 1
								}
								return int32(0)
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
	}
}
func F__ZNSt3__26locale2id5__getEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	v3 = m.G0
	v5 = v3 - int32(16)
	m.G0 = v5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4))) = l0
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(mBase, base.AtomicEA(m, l0, int32(0), 4)))))
	if v9 != int32(-1) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 4))) = v5 + int32(4)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4))) = v5 + int32(12)
		F__ZNSt3__211__call_onceERVmPvPFvS2_E(m, l0, v5+int32(8), int32(6967))
		mBase = m.M
		v24 = m.ExcPending
		if v24 != 0 {
			return int32(0)
		} else {
			v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
			m.G0 = v5 + int32(16)
			return v25 - int32(1)
		}
	} else {
		v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
		m.G0 = v5 + int32(16)
		return v25 - int32(1)
	}
}
func F__ZNSt3__26localeC2ERKS0_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int64
	_ = v16
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v29 int64
	_ = v29
	var v37 int32
	_ = v37
	v7 = m.G0
	v9 = F__Znwm(m, int32(156))
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		v14 = int32(0)
		v15 = int32(m.ExcTag)
		v16 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v7
		if v14 == int32(0) {
		} else {
			v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v22 == int32(0) {
			} else {
				v26 = F_malloc_usable_size(m, v14)
				mBase = m.M
				v29 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v26))
			}
		}
		F_dlfree(m, v14)
		mBase = m.M
		{
			m.ExcTag = uint32(v15)
			m.ExcVals[0] = uint64(v16)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v12 = F__ZNSt3__26locale5__impC2ERKS1_RKNS_12basic_stringIcNS_11char_traitsIcEENS_9allocatorIcEEEEi(m, v9, v11, l2, l3)
		mBase = m.M
		v13 = m.ExcPending
		if v13 != 0 {
			v14 = v9
			v15 = int32(m.ExcTag)
			v16 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v7
			if v14 == int32(0) {
			} else {
				v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v22 == int32(0) {
				} else {
					v26 = F_malloc_usable_size(m, v14)
					mBase = m.M
					v29 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v26))
				}
			}
			F_dlfree(m, v14)
			mBase = m.M
			{
				m.ExcTag = uint32(v15)
				m.ExcVals[0] = uint64(v16)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v12
			v37 = base.AtomicRmwAdd32(m, v12, int32(4), int32(1))
			return l0
		}
	}
}
func F__ZNSt3__26localeD1Ev(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 == int32(27464528) {
		return l0
	} else {
		v8 = base.AtomicRmwAdd32(m, v3, int32(4), int32(-1))
		if v8 != 0 {
			return l0
		} else {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 0, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 8, 4)))
			m.T0[v10].(func(*base.Module, int32))(m, v3)
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return int32(0)
			} else {
				return l0
			}
		}
	}
}
func F__ZNSt3__26threadC2IRFvvEJETnNS_9enable_ifIXntsr7is_sameIu14__remove_cvrefIT_ES0_EE5valueEiE4typeELi0EEEOS5_DpOT0_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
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
	var v17 int64
	_ = v17
	var v23 int32
	_ = v23
	var v27 int32
	_ = v27
	var v30 int64
	_ = v30
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v59 int64
	_ = v59
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v69 int64
	_ = v69
	var v75 int32
	_ = v75
	v6 = m.G0
	v8 = v6 - int32(16)
	m.G0 = v8
	v11 = F__Znwm(m, int32(4))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		v15 = int32(0)
		v16 = int32(m.ExcTag)
		v17 = int64(m.ExcVals[0])
		m.ExcPending = 0
		m.G0 = v8
		if v15 == int32(0) {
		} else {
			v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
			if v23 == int32(0) {
			} else {
				v27 = F_malloc_usable_size(m, v15)
				mBase = m.M
				v30 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v27))
			}
		}
		F_dlfree(m, v15)
		mBase = m.M
		{
			m.ExcTag = uint32(v16)
			m.ExcVals[0] = uint64(v17)
			m.ExcPending = 1
		}
		return int32(0)
	} else {
		v13 = F__ZNSt3__215__thread_structC2Ev(m, v11)
		mBase = m.M
		v14 = m.ExcPending
		if v14 != 0 {
			v15 = v11
			v16 = int32(m.ExcTag)
			v17 = int64(m.ExcVals[0])
			m.ExcPending = 0
			m.G0 = v8
			if v15 == int32(0) {
			} else {
				v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v23 == int32(0) {
				} else {
					v27 = F_malloc_usable_size(m, v15)
					mBase = m.M
					v30 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v27))
				}
			}
			F_dlfree(m, v15)
			mBase = m.M
			{
				m.ExcTag = uint32(v16)
				m.ExcVals[0] = uint64(v17)
				m.ExcPending = 1
			}
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = v13
			v37 = F__Znwm(m, int32(8))
			mBase = m.M
			v38 = m.ExcPending
			if v38 != 0 {
				v68 = int32(m.ExcTag)
				v69 = int64(m.ExcVals[0])
				m.ExcPending = 0
				m.G0 = v8
				F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v8+int32(12))
				mBase = m.M
				v75 = m.ExcPending
				if v75 != 0 {
				} else {
					{
						m.ExcTag = uint32(v68)
						m.ExcVals[0] = uint64(v69)
						m.ExcPending = 1
					}
				}
				return int32(0)
			} else {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 4, 4))) = l1
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 0, 4))) = v13
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4))) = v37
				v46 = F___wrap_pthread_create(m, l0, int32(0), int32(12467), v37)
				mBase = m.M
				v47 = m.ExcPending
				if v47 != 0 {
					v58 = int32(m.ExcTag)
					v59 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v8+int32(8))
					mBase = m.M
					v65 = m.ExcPending
					if v65 != 0 {
					} else {
						{
							m.ExcTag = uint32(v58)
							m.ExcVals[0] = uint64(v59)
							m.ExcPending = 1
						}
					}
					v68 = int32(m.ExcTag)
					v69 = int64(m.ExcVals[0])
					m.ExcPending = 0
					m.G0 = v8
					F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v8+int32(12))
					mBase = m.M
					v75 = m.ExcPending
					if v75 != 0 {
					} else {
						{
							m.ExcTag = uint32(v68)
							m.ExcVals[0] = uint64(v69)
							m.ExcPending = 1
						}
					}
					return int32(0)
				} else {
					if v46 == int32(0) {
						m.G0 = v8 + int32(16)
						return l0
					} else {
						F__ZNSt3__220__throw_system_errorEiPKc(m, v46, int32(8683869))
						mBase = m.M
						v56 = m.ExcPending
						if v56 != 0 {
							v58 = int32(m.ExcTag)
							v59 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZNSt3__210unique_ptrINS_5tupleIJNS0_INS_15__thread_structENS_14default_deleteIS2_EEEEZN7Manager5startEvEUlvE_EEENS3_IS8_EEED2B8ne200100Ev(m, v8+int32(8))
							mBase = m.M
							v65 = m.ExcPending
							if v65 != 0 {
							} else {
								{
									m.ExcTag = uint32(v58)
									m.ExcVals[0] = uint64(v59)
									m.ExcPending = 1
								}
							}
							v68 = int32(m.ExcTag)
							v69 = int64(m.ExcVals[0])
							m.ExcPending = 0
							m.G0 = v8
							F__ZNSt3__210unique_ptrINS_15__thread_structENS_14default_deleteIS1_EEED2B8ne200100Ev(m, v8+int32(12))
							mBase = m.M
							v75 = m.ExcPending
							if v75 != 0 {
							} else {
								{
									m.ExcTag = uint32(v68)
									m.ExcVals[0] = uint64(v69)
									m.ExcPending = 1
								}
							}
							return int32(0)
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
}
func F__ZNSt3__26vectorI10log_file_tNS_9allocatorIS1_EEE13shrink_to_fitEv(m *base.Module) {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int64
	_ = v27
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v62 int32
	_ = v62
	var v66 int32
	_ = v66
	var v69 int64
	_ = v69
	v6 = m.G0
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741520, 0, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741512, 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741516, 0, 4)))
	v14 = v13 - v10
	if base.Ui32(v8-v10) <= base.Ui32(v14) {
		return
	} else {
		v17 = v14 >> (uint(int32(2)) % 32)
		if v13 == v10 {
			v45 = int32(0)
			v46 = v45 + v14
			v49 = v46 - v17<<(uint(int32(2))%32)
			if v14 != 0 {
				base.MemoryCopy(m, v49, v10, v14)
			} else {
			}
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741520, 0, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741516, 0, 4))) = v46
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741512, 0, 4))) = v49
			if v10 == int32(0) {
			} else {
				if v10 == int32(0) {
				} else {
					v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
					if v62 == int32(0) {
					} else {
						v66 = F_malloc_usable_size(m, v10)
						mBase = m.M
						v69 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v66))
					}
				}
				F_dlfree(m, v10)
				mBase = m.M
			}
			return
		} else {
			if base.Ui32(int32(1073741824)) <= base.Ui32(v17) {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v23 = m.ExcPending
				if v23 != 0 {
					v26 = int32(m.ExcTag)
					v27 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v26 == int32(1) {
						m.G0 = v6
						v33 = F___cxa_begin_catch(m, int32(v27))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								m.ExcPending = 0
								m.G0 = v6
								F__ZSt9terminatev(m)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					} else {
						m.ExcPending = 1
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v24 = F__Znwm(m, v14)
				mBase = m.M
				v25 = m.ExcPending
				if v25 != 0 {
					v26 = int32(m.ExcTag)
					v27 = int64(m.ExcVals[0])
					m.ExcPending = 0
					if v26 == int32(1) {
						m.G0 = v6
						v33 = F___cxa_begin_catch(m, int32(v27))
						mBase = m.M
						v34 = m.ExcPending
						if v34 != 0 {
							m.ExcPending = 0
							m.G0 = v6
							F__ZSt9terminatev(m)
							mBase = m.M
							v44 = m.ExcPending
							if v44 != 0 {
								return
							} else {
								base.Wasm_trap_unreachable()
								for {
								}
							}
						} else {
							F___cxa_end_catch(m)
							mBase = m.M
							v36 = m.ExcPending
							if v36 != 0 {
								m.ExcPending = 0
								m.G0 = v6
								F__ZSt9terminatev(m)
								mBase = m.M
								v44 = m.ExcPending
								if v44 != 0 {
									return
								} else {
									base.Wasm_trap_unreachable()
									for {
									}
								}
							} else {
								return
							}
						}
					} else {
						m.ExcPending = 1
						m.ExcPending = 0
						m.G0 = v6
						F__ZSt9terminatev(m)
						mBase = m.M
						v44 = m.ExcPending
						if v44 != 0 {
							return
						} else {
							base.Wasm_trap_unreachable()
							for {
							}
						}
					}
				} else {
					v45 = v24
					v46 = v45 + v14
					v49 = v46 - v17<<(uint(int32(2))%32)
					if v14 != 0 {
						base.MemoryCopy(m, v49, v10, v14)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741520, 0, 4))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741516, 0, 4))) = v46
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18741512, 0, 4))) = v49
					if v10 == int32(0) {
					} else {
						if v10 == int32(0) {
						} else {
							v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v62 == int32(0) {
							} else {
								v66 = F_malloc_usable_size(m, v10)
								mBase = m.M
								v69 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v66))
							}
						}
						F_dlfree(m, v10)
						mBase = m.M
					}
					return
				}
			}
		}
	}
}
func F__ZNSt3__26vectorI11st_point_2dNS_9allocatorIS1_EEE9push_backB8ne200100ERKS1_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v35 int32
	_ = v35
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44, v44__h uint64
	_, _ = v44, v44__h
	var v49 int32
	_ = v49
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v67 int64
	_ = v67
	var v71 int32
	_ = v71
	var v73 int32
	_ = v73
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v9) < base.Ui32(v10) {
		v12 = int32(0)
		base.Simd_p_fx0(m, l1, v9)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9 + int32(16)
		return
	} else {
		v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v20 = v9 - v19
		v22 = v20 >> (uint(int32(4)) % 32)
		v24 = v22 + int32(1)
		if base.Ui32(v24) < base.Ui32(int32(268435456)) {
			v28 = v10 - v19
			v30 = v28 >> (uint(int32(3)) % 32)
			if base.Ui32(v24) < base.Ui32(v30) {
				v32 = v30
			} else {
				v32 = v24
			}
			if base.Ui32(int32(2147483632)) <= base.Ui32(v28) {
				v35 = int32(268435455)
			} else {
				v35 = v32
			}
			if base.Ui32(int32(268435456)) <= base.Ui32(v35) {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v73 = m.ExcPending
				if v73 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v39 = v35 << (uint(int32(4)) % 32)
				v40 = F__Znwm(m, v39)
				mBase = m.M
				v41 = m.ExcPending
				if v41 != 0 {
					return
				} else {
					v42 = v40 + v20
					v43 = int32(0)
					base.Simd_p_fx0(m, l1, v42)
					v49 = v42 - v22<<(uint(int32(4))%32)
					if v20 != 0 {
						base.MemoryCopy(m, v49, v19, v20)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v39 + v40
					v54 = v42 + int32(16)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v49
					if v19 != 0 {
						if v19 == int32(0) {
						} else {
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v60 == int32(0) {
							} else {
								v64 = F_malloc_usable_size(m, v19)
								mBase = m.M
								v67 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v64))
							}
						}
						F_dlfree(m, v19)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v54
					return
				}
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v71 = m.ExcPending
			if v71 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__26vectorIP8dtuple_tNS_9allocatorIS2_EEE9push_backB8ne200100ERKS2_(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v60 int32
	_ = v60
	var v63 int64
	_ = v63
	var v67 int32
	_ = v67
	var v69 int32
	_ = v69
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v9) < base.Ui32(v10) {
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = v12
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v9 + int32(4)
		return
	} else {
		v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v18 = v9 - v17
		v20 = v18 >> (uint(int32(2)) % 32)
		v22 = v20 + int32(1)
		if base.Ui32(v22) < base.Ui32(int32(1073741824)) {
			v26 = v10 - v17
			v28 = v26 >> (uint(int32(1)) % 32)
			if base.Ui32(v22) < base.Ui32(v28) {
				v30 = v28
			} else {
				v30 = v22
			}
			if base.Ui32(int32(2147483644)) <= base.Ui32(v26) {
				v33 = int32(1073741823)
			} else {
				v33 = v30
			}
			if base.Ui32(int32(1073741824)) <= base.Ui32(v33) {
				F__ZSt28__throw_bad_array_new_lengthB8ne200100v(m)
				mBase = m.M
				v69 = m.ExcPending
				if v69 != 0 {
					return
				} else {
					base.Wasm_trap_unreachable()
					for {
					}
				}
			} else {
				v37 = v33 << (uint(int32(2)) % 32)
				v38 = F__Znwm(m, v37)
				mBase = m.M
				v39 = m.ExcPending
				if v39 != 0 {
					return
				} else {
					v40 = v38 + v18
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 4))) = v41
					v45 = v40 - v20<<(uint(int32(2))%32)
					if v18 != 0 {
						base.MemoryCopy(m, v45, v17, v18)
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v37 + v38
					v50 = v40 + int32(4)
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v45
					if v17 != 0 {
						if v17 == int32(0) {
						} else {
							v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
							if v56 == int32(0) {
							} else {
								v60 = F_malloc_usable_size(m, v17)
								mBase = m.M
								v63 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v60))
							}
						}
						F_dlfree(m, v17)
						mBase = m.M
					} else {
					}
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v50
					return
				}
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v67 = m.ExcPending
			if v67 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__26vectorIPNS_6locale5facetENS_15__sso_allocatorIS3_Lm30EEEED2B8ne200100Ev(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int64
	_ = v21
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v3 != 0 {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v3
		if l0+int32(12) == v3 {
			v8 = int32(0)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 1))) = uint8(v8)
			return
		} else {
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			if v3 == int32(0) {
			} else {
				v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
				if v14 == int32(0) {
				} else {
					v18 = F_malloc_usable_size(m, v3)
					mBase = m.M
					v21 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v18))
				}
			}
			F_dlfree(m, v3)
			mBase = m.M
			return
		}
	} else {
		return
	}
}
func F__ZNSt3__26vectorIy12ut_allocatorIyLb1EEE9push_backB8ne200100ERKy(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int64
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int64
	_ = v41
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v85 int32
	_ = v85
	var v86, v86__h uint64
	_, _ = v86, v86__h
	var v89 int32
	_ = v89
	var v94 int32
	_ = v94
	var v97 int32
	_ = v97
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v111 int32
	_ = v111
	var v113 int32
	_ = v113
	var v122 int64
	_ = v122
	var v124 int32
	_ = v124
	var v127 int32
	_ = v127
	var v141 int32
	_ = v141
	var v144 int32
	_ = v144
	var v160 int32
	_ = v160
	var v164 int32
	_ = v164
	var v167 int64
	_ = v167
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	if base.Ui32(v13) < base.Ui32(v14) {
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 8))) = v16
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13 + int32(8)
		return
	} else {
		v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v22 = v13 - v21
		v26 = v22>>(uint(int32(3))%32) + int32(1)
		if base.Ui32(v26) < base.Ui32(int32(536870912)) {
			v30 = v14 - v21
			v32 = v30 >> (uint(int32(2)) % 32)
			if base.Ui32(v26) < base.Ui32(v32) {
				v34 = v32
			} else {
				v34 = v26
			}
			if base.Ui32(int32(2147483640)) <= base.Ui32(v30) {
				v37 = int32(536870911)
			} else {
				v37 = v34
			}
			v38 = F__ZN12ut_allocatorINSt3__219__forward_list_nodeIP8rtr_infoPvEELb1EE8allocateEmPKS5_jbb(m, v37)
			mBase = m.M
			v39 = m.ExcPending
			if v39 != 0 {
				return
			} else {
				v40 = v38 + v22
				v41 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 8))) = v41
				v47 = v40 + int32(8)
				v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
				v51 = v40 + (v48 - v49)
				if v48 == v49 {
					v144 = v48
				} else {
					v55 = v49 - v48 - int32(8)
					if base.Ui32(v55) < base.Ui32(int32(72)) {
						v99 = v51
						v101 = v48
						v111 = v99
						v113 = v101
						for {
							v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
							*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v122
							v124 = int32(8)
							v127 = v113 + v124
							if v127 != v49 {
								v111 = v111 + v124
								v113 = v127
								continue
							} else {
								break
							}
							break
						}
					} else {
						if base.Ui32(int32(-16)) < base.Ui32(v49+v21-(v13+v38)) {
							v99 = v51
							v101 = v48
							v111 = v99
							v113 = v101
							for {
								v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v122
								v124 = int32(8)
								v127 = v113 + v124
								if v127 != v49 {
									v111 = v111 + v124
									v113 = v127
									continue
								} else {
									break
								}
								break
							}
						} else {
							v63 = int32(3)
							v66 = int32(base.Ui32(v55)>>(uint(v63)%32)) + int32(1)
							v68 = v66 & int32(1073741822)
							v70 = v68 << (uint(v63) % 32)
							v75 = v48
							v77 = v51
							v79 = v68
							for {
								v85 = int32(0)
								base.Simd_p_fx0(m, v75, v77)
								v89 = int32(16)
								v94 = v79 - int32(2)
								if v94 != 0 {
									v75 = v75 + v89
									v77 = v77 + v89
									v79 = v94
									continue
								} else {
									break
								}
								break
							}
							if v68 == v66 {
							} else {
								v99 = v51 + v70
								v101 = v48 + v70
								v111 = v99
								v113 = v101
								for {
									v122 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v113)), 0, 8)))
									*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v111)), 0, 8))) = v122
									v124 = int32(8)
									v127 = v113 + v124
									if v127 != v49 {
										v111 = v111 + v124
										v113 = v127
										continue
									} else {
										break
									}
									break
								}
							}
						}
					}
					v141 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
					v144 = v141
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v38 + v37<<(uint(int32(3))%32)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v47
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = v51
				if v144 != 0 {
					if v144 == int32(0) {
					} else {
						v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18774104, 0, 4)))
						if v160 == int32(0) {
						} else {
							v164 = F_malloc_usable_size(m, v144)
							mBase = m.M
							v167 = base.AtomicRmwSub64(m, int32(0), int32(18831504), base.I64_extend_i32_u(v164))
						}
					}
					F_dlfree(m, v144)
					mBase = m.M
				} else {
				}
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v47
				return
			}
		} else {
			F__ZNSt3__26vectorINS_4pairIPNS_18condition_variableEPNS_5mutexEEENS_18__hidden_allocatorIS6_EEE20__throw_length_errorB8ne200100Ev(m)
			mBase = m.M
			v97 = m.ExcPending
			if v97 != 0 {
				return
			} else {
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func F__ZNSt3__27__sort4B8ne200100INS_17_ClassicAlgPolicyERZN12dict_table_t15prepare_instantERKS2_PKmRjEUlRK12dict_field_tSA_E_PS8_TnNS_9enable_ifIXnt21__use_branchless_sortIT0_T1_EEiE4typeELi0EEEvSG_SG_SG_SG_SF_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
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
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v26 int64
	_ = v26
	var v27 int64
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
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
	var v46 int64
	_ = v46
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v59 int64
	_ = v59
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v67 int32
	_ = v67
	var v69 int64
	_ = v69
	var v70 int64
	_ = v70
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v107 int32
	_ = v107
	var v111 int64
	_ = v111
	var v112 int64
	_ = v112
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v123 int32
	_ = v123
	var v124 int32
	_ = v124
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v131 int64
	_ = v131
	var v132 int64
	_ = v132
	var v134 int32
	_ = v134
	var v135 int32
	_ = v135
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v143 int32
	_ = v143
	var v144 int32
	_ = v144
	var v146 int32
	_ = v146
	var v147 int32
	_ = v147
	var v151 int64
	_ = v151
	var v152 int64
	_ = v152
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v160 int32
	_ = v160
	v9 = m.G0
	v11 = v9 - int32(16)
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 8, 4)))
	v14 = int32(1023)
	v15 = v13 & v14
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 8, 4)))
	v19 = v17 & v14
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 8, 4)))
	if base.Ui32(v21&v14) <= base.Ui32(v19) {
		if base.Ui32(v19) <= base.Ui32(v15) {
		} else {
			v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v27 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v27
			v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v30
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v26
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v29
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v26
			v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4))) = v35
			v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v37)), 8, 4)))
			v39 = int32(1023)
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 8, 4)))
			if base.Ui32(v42&v39) <= base.Ui32(v38&v39) {
			} else {
				v46 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v47 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v47
				v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 4))) = v50
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v46
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v49
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v46
				v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v55
			}
		}
	} else {
		if base.Ui32(v15) < base.Ui32(v19) {
			v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v59 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v59
			v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 4))) = v62
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v58
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v61
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v58
			v67 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4))) = v67
		} else {
			v69 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
			v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v70
			v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
			v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 4))) = v73
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v69
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v72
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v69
			v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v78
			v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
			v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 8, 4)))
			v82 = int32(1023)
			v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v85 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v84)), 8, 4)))
			if base.Ui32(v85&v82) <= base.Ui32(v81&v82) {
			} else {
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				v90 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v90
				v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
				v93 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v93
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v89
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v92
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v89
				v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4))) = v98
			}
		}
	}
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v102)), 8, 4)))
	v104 = int32(1023)
	v106 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v106)), 8, 4)))
	if base.Ui32(v107&v104) <= base.Ui32(v103&v104) {
	} else {
		v111 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
		v112 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v112
		v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
		v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 7, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4))) = v115
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 8))) = v111
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v114
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v111
		v120 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 7, 4))) = v120
		v122 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
		v123 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 8, 4)))
		v124 = int32(1023)
		v126 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
		v127 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v126)), 8, 4)))
		if base.Ui32(v127&v124) <= base.Ui32(v123&v124) {
		} else {
			v131 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
			v132 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v132
			v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
			v135 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v135
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8))) = v131
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v134
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v131
			v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 7, 4))) = v140
			v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
			v143 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v142)), 8, 4)))
			v144 = int32(1023)
			v146 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
			v147 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v146)), 8, 4)))
			if base.Ui32(v147&v144) <= base.Ui32(v143&v144) {
			} else {
				v151 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
				v152 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v152
				v154 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
				v155 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 4))) = v155
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8))) = v151
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 8, 4))) = v154
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = v151
				v160 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 7, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 7, 4))) = v160
			}
		}
	}
	return
}
func F__ZNSt3__2L19utf8_to_ucs4_lengthEPKhS1_mmNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v60 int32
	_ = v60
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v95 int32
	_ = v95
	var v114 int32
	_ = v114
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	var v137 int32
	_ = v137
	var v159 int32
	_ = v159
	var v160 int32
	_ = v160
	var v170 int32
	_ = v170
	if l1-l0 < int32(3) {
		v31 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if base.Ui32(l1) <= base.Ui32(v31) {
		v170 = v31
		goto L9
	} else {
		goto L10
	}
L2:
	;
	if l4&int32(4) == int32(0) {
		v31 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v18 != int32(239) {
		v31 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v21 != int32(187) {
		v31 = l0
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v26 == int32(191) {
		goto L6
	} else {
		goto L7
	}
L6:
	;
	v29 = int32(3)
	goto L8
L7:
	;
	v29 = int32(0)
	goto L8
L8:
	;
	v31 = l0 + v29
	goto L1
L9:
	;
	return v170 - l0
L10:
	;
	if l2 == int32(0) {
		v170 = v31
		goto L9
	} else {
		goto L11
	}
L11:
	;
	v41 = v31
	v44 = int32(1)
	goto L12
L12:
	;
	v46 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 0, 1))))
	v48 = v46 & int32(255)
	if int32(0) <= v46 {
		goto L15
	} else {
		goto L16
	}
L13:
	;
	v170 = v160
	goto L9
L14:
	;
	v160 = v159 + v41
	if base.Ui32(l1) <= base.Ui32(v160) {
		v170 = v160
		goto L9
	} else {
		goto L51
	}
L15:
	;
	if base.Ui32(l3) < base.Ui32(v48) {
		v170 = v41
		goto L9
	} else {
		goto L18
	}
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v46) < base.Ui32(int32(-62)) {
		v170 = v41
		goto L9
	} else {
		goto L19
	}
L18:
	;
	v159 = int32(1)
	goto L14
L19:
	;
	if base.Ui32(v46) <= base.Ui32(int32(-33)) {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	if l1-v41 < int32(2) {
		v170 = v41
		goto L9
	} else {
		goto L23
	}
L21:
	;
	goto L22
L22:
	;
	if base.Ui32(v46) <= base.Ui32(int32(-17)) {
		goto L26
	} else {
		goto L27
	}
L23:
	;
	v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	if v60&int32(192) != int32(128) {
		v170 = v41
		goto L9
	} else {
		goto L24
	}
L24:
	;
	if base.Ui32(l3) < base.Ui32(v60&int32(63)|v48<<(uint(int32(6))%32)&int32(1984)) {
		v170 = v41
		goto L9
	} else {
		goto L25
	}
L25:
	;
	v159 = int32(2)
	goto L14
L26:
	;
	if l1-v41 < int32(3) {
		v170 = v41
		goto L9
	} else {
		goto L29
	}
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(int32(-12)) < base.Ui32(v46) {
		v170 = v41
		goto L9
	} else {
		goto L39
	}
L29:
	;
	v79 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v80 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	switch v48 - int32(224) {
	case 0:
		goto L33
	default:
		goto L31
	case 13:
		goto L32
	}
L30:
	;
	if v79&int32(192) != int32(128) {
		v170 = v41
		goto L9
	} else {
		goto L37
	}
L31:
	;
	if int32(-65) < v80 {
		v170 = v41
		goto L9
	} else {
		goto L36
	}
L32:
	;
	if v80 < int32(-96) {
		goto L30
	} else {
		goto L35
	}
L33:
	;
	if v80&int32(-32) == int32(-96) {
		goto L30
	} else {
		goto L34
	}
L34:
	;
	v170 = v41
	goto L9
L35:
	;
	v170 = v41
	goto L9
L36:
	;
	goto L30
L37:
	;
	v95 = int32(63)
	if base.Ui32(l3) < base.Ui32(v79&v95|(v48<<(uint(int32(12))%32)&int32(61440)|v80&v95<<(uint(int32(6))%32))) {
		v170 = v41
		goto L9
	} else {
		goto L38
	}
L38:
	;
	v159 = int32(3)
	goto L14
L39:
	;
	if l1-v41 < int32(4) {
		v170 = v41
		goto L9
	} else {
		goto L40
	}
L40:
	;
	v114 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 3, 1))))
	v115 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 2, 1))))
	v116 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 1, 1))))
	switch v48 - int32(240) {
	case 0:
		goto L44
	default:
		goto L42
	case 4:
		goto L43
	}
L41:
	;
	if v115&int32(192) != int32(128) {
		v170 = v41
		goto L9
	} else {
		goto L48
	}
L42:
	;
	if int32(-65) < v116 {
		v170 = v41
		goto L9
	} else {
		goto L47
	}
L43:
	;
	if v116 < int32(-112) {
		goto L41
	} else {
		goto L46
	}
L44:
	;
	if base.Ui32((v116+int32(112))&int32(255)) < base.Ui32(int32(48)) {
		goto L41
	} else {
		goto L45
	}
L45:
	;
	v170 = v41
	goto L9
L46:
	;
	v170 = v41
	goto L9
L47:
	;
	goto L41
L48:
	;
	if v114&int32(192) != int32(128) {
		v170 = v41
		goto L9
	} else {
		goto L49
	}
L49:
	;
	v137 = int32(63)
	if base.Ui32(l3) < base.Ui32(v114&v137|(v115<<(uint(int32(6))%32)&int32(4032)|(v48<<(uint(int32(18))%32)&int32(1835008)|v116&v137<<(uint(int32(12))%32)))) {
		v170 = v41
		goto L9
	} else {
		goto L50
	}
L50:
	;
	v159 = int32(4)
	goto L14
L51:
	;
	if base.Ui32(v44) < base.Ui32(l2) {
		v41 = v160
		v44 = v44 + int32(1)
		goto L12
	} else {
		goto L52
	}
L52:
	;
	goto L13
}
func F__ZNSt3__2L22utf16le_to_ucs4_lengthEPKhS1_mmNS_12codecvt_modeE(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	var v66 int32
	_ = v66
	var v71 int32
	_ = v71
	var v80 int32
	_ = v80
	var v92 int32
	_ = v92
	var v103 int32
	_ = v103
	if l1-l0 < int32(2) {
		v28 = l0
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v30 = l1 - int32(1)
	if base.Ui32(v30) <= base.Ui32(v28) {
		v103 = v28
		goto L8
	} else {
		goto L9
	}
L2:
	;
	if l4&int32(4) == int32(0) {
		v28 = l0
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v18 != int32(255) {
		v28 = l0
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v23 == int32(254) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v26 = int32(2)
	goto L7
L6:
	;
	v26 = int32(0)
	goto L7
L7:
	;
	v28 = l0 + v26
	goto L1
L8:
	;
	return v103 - l0
L9:
	;
	if l2 == int32(0) {
		v103 = v28
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v39 = int32(1)
	v40 = v28
	goto L11
L11:
	;
	v45 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 1, 1))))
	v47 = v45 << (uint(int32(8)) % 32)
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 0, 1))))
	v49 = v47 | v48
	v51 = v47 & int32(64512)
	if v51 != int32(55296) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	v103 = v92
	goto L8
L13:
	;
	if base.Ui32(v30) <= base.Ui32(v92) {
		v103 = v92
		goto L8
	} else {
		goto L25
	}
L14:
	;
	if v51 == int32(56320) {
		v103 = v40
		goto L8
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if l1-v40 < int32(4) {
		v103 = v40
		goto L8
	} else {
		goto L22
	}
L17:
	;
	v58 = base.B2i32(base.Ui32(l3) < base.Ui32(v49))
	if base.Ui32(l3) < base.Ui32(v49) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v59 = int32(0)
	goto L20
L19:
	;
	v59 = int32(2)
	goto L20
L20:
	;
	v60 = v40 + v59
	if v58 == int32(0) {
		v92 = v60
		goto L13
	} else {
		goto L21
	}
L21:
	;
	v103 = v60
	goto L8
L22:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 3, 1))))
	if v66&int32(252) != int32(220) {
		v103 = v40
		goto L8
	} else {
		goto L23
	}
L23:
	;
	v71 = int32(10)
	v80 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 2, 1))))
	if base.Ui32(l3) < base.Ui32(v49<<(uint(v71)%32)&int32(983040)|v48<<(uint(v71)%32)&int32(64512)|(v80|v66<<(uint(int32(8))%32)&int32(768))+int32(65536)) {
		v103 = v40
		goto L8
	} else {
		goto L24
	}
L24:
	;
	v92 = v40 + int32(4)
	goto L13
L25:
	;
	if base.Ui32(v39) < base.Ui32(l2) {
		v39 = v39 + int32(1)
		v40 = v92
		goto L11
	} else {
		goto L26
	}
L26:
	;
	goto L12
}

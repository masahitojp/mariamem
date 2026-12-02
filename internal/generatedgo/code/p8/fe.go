package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_fe_copy(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int64
	_ = v7
	var v8 int32
	_ = v8
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v5 = int32(0)
	v6, v6__h = base.Simd_p_v128_load(m, l1, v5)
	v7 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v8 = int32(16)
	base.Simd_p_fx145(m, l1, l0)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = v7
	base.Simd_p_v128_store(m, l0, v5, v6, v6__h)
	return
}
func F_fe_mul(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v55 int32
	_ = v55
	var v56 int64
	_ = v56
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int64
	_ = v60
	var v62 int64
	_ = v62
	var v63 int64
	_ = v63
	var v66 int32
	_ = v66
	var v67 int64
	_ = v67
	var v68 int64
	_ = v68
	var v71 int32
	_ = v71
	var v72 int64
	_ = v72
	var v73 int32
	_ = v73
	var v76 int64
	_ = v76
	var v79 int32
	_ = v79
	var v80 int64
	_ = v80
	var v81 int64
	_ = v81
	var v84 int32
	_ = v84
	var v85 int64
	_ = v85
	var v86 int32
	_ = v86
	var v89 int64
	_ = v89
	var v92 int32
	_ = v92
	var v93 int64
	_ = v93
	var v94 int64
	_ = v94
	var v97 int32
	_ = v97
	var v98 int32
	_ = v98
	var v100 int64
	_ = v100
	var v101 int32
	_ = v101
	var v104 int64
	_ = v104
	var v107 int32
	_ = v107
	var v110 int64
	_ = v110
	var v111 int64
	_ = v111
	var v114 int32
	_ = v114
	var v117 int64
	_ = v117
	var v118 int32
	_ = v118
	var v121 int64
	_ = v121
	var v125 int64
	_ = v125
	var v128 int64
	_ = v128
	var v133 int64
	_ = v133
	var v140 int64
	_ = v140
	var v141 int64
	_ = v141
	var v146 int64
	_ = v146
	var v162 int64
	_ = v162
	var v172 int64
	_ = v172
	var v173 int64
	_ = v173
	var v174 int64
	_ = v174
	var v175 int64
	_ = v175
	var v177 int64
	_ = v177
	var v178 int64
	_ = v178
	var v179 int64
	_ = v179
	var v180 int64
	_ = v180
	var v182 int64
	_ = v182
	var v184 int64
	_ = v184
	var v185 int64
	_ = v185
	var v187 int64
	_ = v187
	var v196 int64
	_ = v196
	var v201 int64
	_ = v201
	var v219 int64
	_ = v219
	var v257 int64
	_ = v257
	var v259 int64
	_ = v259
	var v262 int64
	_ = v262
	var v264 int64
	_ = v264
	var v267 int64
	_ = v267
	var v269 int64
	_ = v269
	var v272 int64
	_ = v272
	var v287 int64
	_ = v287
	var v296 int64
	_ = v296
	var v298 int64
	_ = v298
	var v299 int64
	_ = v299
	var v301 int64
	_ = v301
	var v324 int64
	_ = v324
	var v326 int64
	_ = v326
	var v329 int64
	_ = v329
	var v346 int64
	_ = v346
	var v353 int64
	_ = v353
	var v355 int64
	_ = v355
	var v358 int64
	_ = v358
	var v363 int64
	_ = v363
	var v368 int64
	_ = v368
	var v370 int64
	_ = v370
	var v373 int64
	_ = v373
	var v377 int64
	_ = v377
	var v401 int64
	_ = v401
	var v403 int64
	_ = v403
	var v406 int64
	_ = v406
	var v418 int64
	_ = v418
	var v420 int64
	_ = v420
	var v423 int64
	_ = v423
	var v427 int64
	_ = v427
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	v56 = base.I64_extend_i32_s(v55)
	v57 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v58 = int32(1)
	v60 = base.I64_extend_i32_s(v57 << (uint(v58) % 32))
	v62 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))))
	v63 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))))
	v66 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 4)))
	v67 = base.I64_extend_i32_s(v66)
	v68 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))))
	v71 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 12, 4)))
	v72 = base.I64_extend_i32_s(v71)
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v76 = base.I64_extend_i32_s(v73 << (uint(v58) % 32))
	v79 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 16, 4)))
	v80 = base.I64_extend_i32_s(v79)
	v81 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4))))
	v84 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 20, 4)))
	v85 = base.I64_extend_i32_s(v84)
	v86 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v89 = base.I64_extend_i32_s(v86 << (uint(v58) % 32))
	v92 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 24, 4)))
	v93 = base.I64_extend_i32_s(v92)
	v94 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))))
	v97 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 28, 4)))
	v98 = int32(19)
	v100 = base.I64_extend_i32_s(v97 * v98)
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v104 = base.I64_extend_i32_s(v101 << (uint(v58) % 32))
	v107 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 32, 4)))
	v110 = base.I64_extend_i32_s(v107 * v98)
	v111 = int64(*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))))
	v114 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 36, 4)))
	v117 = base.I64_extend_i32_s(v114 * v98)
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v121 = base.I64_extend_i32_s(v118 << (uint(v58) % 32))
	v125 = base.I64_extend_i32_s(v57)
	v128 = base.I64_extend_i32_s(v73)
	v133 = base.I64_extend_i32_s(v86)
	v140 = base.I64_extend_i32_s(v92 * v98)
	v141 = base.I64_extend_i32_s(v101)
	v146 = base.I64_extend_i32_s(v118)
	v162 = base.I64_extend_i32_s(v84 * v98)
	v172 = v56*v76 + v62*v68 + v81*v67 + v72*v89 + v94*v80 + v162*v104 + v111*v140 + v100*v121 + v110*v63 + v117*v60
	v173 = int64(33554432)
	v174 = v172 + v173
	v175 = int64(26)
	v177 = v68*v56 + v62*v125 + v67*v128 + v81*v72 + v80*v133 + v94*v85 + v140*v141 + v111*v100 + v110*v146 + v117*v63 + v174>>(uint(v175)%64)
	v178 = int64(16777216)
	v179 = v177 + v178
	v180 = int64(25)
	v182 = v56*v60 + v62*v63 + v67*v68 + v72*v76 + v80*v81 + v85*v89 + v93*v94 + v100*v104 + v110*v111 + v117*v121 + v179>>(uint(v180)%64)
	v184 = v182 + v173
	v185 = int64(4227858432)
	v187 = v182 - v184&v185
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = uint32(v187)
	v196 = base.I64_extend_i32_s(v71 * v98)
	v201 = base.I64_extend_i32_s(v79 * v98)
	v219 = base.I64_extend_i32_s(v66 * v98)
	v257 = base.I64_extend_i32_s(v55*v98)*v104 + v62*v94 + v111*v219 + v196*v121 + v63*v201 + v60*v162 + v68*v140 + v100*v76 + v110*v81 + v117*v89
	v259 = v257 + v173
	v262 = v94*v56 + v62*v133 + v219*v141 + v111*v196 + v201*v146 + v63*v162 + v140*v125 + v68*v100 + v110*v128 + v117*v81 + v259>>(uint(v175)%64)
	v264 = v262 + v178
	v267 = v56*v89 + v62*v81 + v94*v67 + v196*v104 + v111*v201 + v121*v162 + v63*v140 + v100*v60 + v110*v68 + v117*v76 + v264>>(uint(v180)%64)
	v269 = v267 + v173
	v272 = v267 - v269&v185
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = uint32(v272)
	v287 = base.I64_extend_i32_s(v97)
	v296 = v63*v56 + v62*v146 + v67*v125 + v68*v72 + v80*v128 + v81*v85 + v133*v93 + v94*v287 + v110*v141 + v117*v111 + v184>>(uint(v175)%64)
	v298 = v296 + v178
	v299 = int64(4261412864)
	v301 = v296 - v298&v299
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = uint32(v301)
	v324 = v81*v56 + v62*v128 + v67*v133 + v94*v72 + v201*v141 + v111*v162 + v140*v146 + v63*v100 + v110*v125 + v117*v68 + v269>>(uint(v175)%64)
	v326 = v324 + v178
	v329 = v324 - v326&v299
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = uint32(v329)
	v346 = base.I64_extend_i32_s(v107)
	v353 = v56*v121 + v62*v111 + v63*v67 + v72*v60 + v68*v80 + v76*v85 + v81*v93 + v287*v89 + v94*v346 + v117*v104 + v298>>(uint(v180)%64)
	v355 = v353 + v173
	v358 = v353 - v355&v185
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = uint32(v358)
	v363 = int64(-67108864)
	v368 = v172 - v174&v363 + v326>>(uint(v180)%64)
	v370 = v368 + v173
	v373 = v177 - v179&v299 + int64(base.Ui64(v370)>>(uint(v175)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v373)
	v377 = v368 - v370&v185
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v377)
	v401 = v111*v56 + v62*v141 + v67*v146 + v63*v72 + v80*v125 + v68*v85 + v128*v93 + v81*v287 + v346*v133 + v94*base.I64_extend_i32_s(v114) + v355>>(uint(v175)%64)
	v403 = v401 + v178
	v406 = v401 - v403&v299
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = uint32(v406)
	v418 = v257 - v259&v363 + v403>>(uint(v180)%64)*int64(19)
	v420 = v418 + v173
	v423 = v262 - v264&v299 + int64(base.Ui64(v420)>>(uint(v175)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v423)
	v427 = v418 - v420&v185
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v427)
	return
}

package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_fe_1(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	v2, v2__h = 0x0, 0x0
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(1)
	base.Simd_p_v128_store(m, l0, int32(4), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(20), v2, v2__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = int32(0)
	return
}
func F_fe_sq2(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int64
	_ = v43
	var v44 int32
	_ = v44
	var v47 int64
	_ = v47
	var v49 int32
	_ = v49
	var v50 int64
	_ = v50
	var v53 int32
	_ = v53
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v64 int64
	_ = v64
	var v65 int64
	_ = v65
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v71 int64
	_ = v71
	var v72 int32
	_ = v72
	var v78 int32
	_ = v78
	var v81 int64
	_ = v81
	var v82 int32
	_ = v82
	var v85 int64
	_ = v85
	var v88 int64
	_ = v88
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	var v92 int64
	_ = v92
	var v97 int64
	_ = v97
	var v98 int64
	_ = v98
	var v101 int64
	_ = v101
	var v106 int64
	_ = v106
	var v109 int64
	_ = v109
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v126 int64
	_ = v126
	var v133 int64
	_ = v133
	var v135 int64
	_ = v135
	var v136 int64
	_ = v136
	var v138 int64
	_ = v138
	var v144 int64
	_ = v144
	var v149 int64
	_ = v149
	var v152 int64
	_ = v152
	var v162 int64
	_ = v162
	var v164 int64
	_ = v164
	var v168 int64
	_ = v168
	var v179 int64
	_ = v179
	var v181 int64
	_ = v181
	var v197 int64
	_ = v197
	var v199 int64
	_ = v199
	var v202 int64
	_ = v202
	var v217 int64
	_ = v217
	var v219 int64
	_ = v219
	var v220 int64
	_ = v220
	var v222 int64
	_ = v222
	var v237 int64
	_ = v237
	var v239 int64
	_ = v239
	var v242 int64
	_ = v242
	var v253 int64
	_ = v253
	var v260 int64
	_ = v260
	var v262 int64
	_ = v262
	var v265 int64
	_ = v265
	var v270 int64
	_ = v270
	var v275 int64
	_ = v275
	var v277 int64
	_ = v277
	var v280 int64
	_ = v280
	var v284 int64
	_ = v284
	var v299 int64
	_ = v299
	var v301 int64
	_ = v301
	var v304 int64
	_ = v304
	var v316 int64
	_ = v316
	var v318 int64
	_ = v318
	var v321 int64
	_ = v321
	var v325 int64
	_ = v325
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v41 = int32(1)
	v43 = base.I64_extend_i32_s(v40 << (uint(v41) % 32))
	v44 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v47 = base.I64_extend_i32_s(v44 << (uint(v41) % 32))
	v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v50 = base.I64_extend_i32_s(v49)
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v54 = base.I64_extend_i32_s(v53)
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v58 = base.I64_extend_i32_s(v55 << (uint(v41) % 32))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v62 = int32(38)
	v64 = base.I64_extend_i32_s(v61 * v62)
	v65 = base.I64_extend_i32_s(v61)
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v69 = int32(19)
	v71 = base.I64_extend_i32_s(v68 * v69)
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v81 = base.I64_extend_i32_s(v78 * v62)
	v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v85 = base.I64_extend_i32_s(v82 << (uint(v41) % 32))
	v88 = int64(1)
	v89 = (v43*v47 + v50*v50 + v54*v58 + v64*v65 + v71*base.I64_extend_i32_s(v72<<(uint(v41)%32)) + v81*v85) << (uint(v88) % 64)
	v90 = int64(33554432)
	v91 = v89 + v90
	v92 = int64(26)
	v97 = base.I64_extend_i32_s(v49 << (uint(v41) % 32))
	v98 = base.I64_extend_i32_s(v40)
	v101 = base.I64_extend_i32_s(v82)
	v106 = base.I64_extend_i32_s(v61 << (uint(v41) % 32))
	v109 = base.I64_extend_i32_s(v72)
	v114 = v91>>(uint(v92)%64) + (v47*v54+v97*v98+v101*v58+v71*v106+v81*v109)<<(uint(v88)%64)
	v115 = int64(16777216)
	v116 = v114 + v115
	v117 = int64(25)
	v126 = base.I64_extend_i32_s(v68)
	v133 = v116>>(uint(v117)%64) + (v43*v98+v54*v97+v47*v85+v58*v109+v71*v126+v81*v106)<<(uint(v88)%64)
	v135 = v133 + v90
	v136 = int64(4227858432)
	v138 = v133 - v135&v136
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = uint32(v138)
	v144 = base.I64_extend_i32_s(v55)
	v149 = base.I64_extend_i32_s(v72 * v69)
	v152 = base.I64_extend_i32_s(v53 << (uint(v41) % 32))
	v162 = (base.I64_extend_i32_s(v82*v62)*v101 + v144*v144 + v149*v152 + v43*v64 + v71*v97 + v47*v81) << (uint(v88) % 64)
	v164 = v162 + v90
	v168 = base.I64_extend_i32_s(v44)
	v179 = v164>>(uint(v92)%64) + (v149*v85+v58*v168+v54*v64+v71*v43+v81*v50)<<(uint(v88)%64)
	v181 = v179 + v115
	v197 = v181>>(uint(v117)%64) + (v58*v50+v47*v168+v149*v109+v85*v64+v71*v152+v81*v43)<<(uint(v88)%64)
	v199 = v197 + v90
	v202 = v197 - v199&v136
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = uint32(v202)
	v217 = (v97*v101+v54*v43+v47*v109+v58*v65+v81*v126)<<(uint(v88)%64) + v135>>(uint(v92)%64)
	v219 = v217 + v115
	v220 = int64(4261412864)
	v222 = v217 - v219&v220
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = uint32(v222)
	v237 = (v58*v98+v47*v50+v109*v64+v71*v85+v81*v54)<<(uint(v88)%64) + v199>>(uint(v92)%64)
	v239 = v237 + v115
	v242 = v237 - v239&v220
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = uint32(v242)
	v253 = base.I64_extend_i32_s(v78)
	v260 = (v109*v97+v54*v54+v43*v85+v47*v106+v58*v126+v81*v253)<<(uint(v88)%64) + v219>>(uint(v117)%64)
	v262 = v260 + v90
	v265 = v260 - v262&v136
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = uint32(v265)
	v270 = int64(-67108864)
	v275 = v89 - v91&v270 + v239>>(uint(v117)%64)
	v277 = v275 + v90
	v280 = v114 - v116&v220 + int64(base.Ui64(v277)>>(uint(v92)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v280)
	v284 = v275 - v277&v136
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v284)
	v299 = (v43*v109+v101*v152+v97*v65+v47*v126+v58*v253)<<(uint(v88)%64) + v262>>(uint(v92)%64)
	v301 = v299 + v115
	v304 = v299 - v301&v220
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = uint32(v304)
	v316 = v162 - v164&v270 + v301>>(uint(v117)%64)*int64(19)
	v318 = v316 + v90
	v321 = v179 - v181&v220 + int64(base.Ui64(v318)>>(uint(v92)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v321)
	v325 = v316 - v318&v136
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v325)
	return
}

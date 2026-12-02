package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F___fe_getround(m *base.Module) int32 {
	return int32(0)
}
func F_fe_sq(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v40 int64
	_ = v40
	var v41 int64
	_ = v41
	var v43 int32
	_ = v43
	var v44 int64
	_ = v44
	var v45 int32
	_ = v45
	var v48 int64
	_ = v48
	var v51 int32
	_ = v51
	var v54 int64
	_ = v54
	var v55 int32
	_ = v55
	var v58 int64
	_ = v58
	var v61 int32
	_ = v61
	var v62 int64
	_ = v62
	var v63 int32
	_ = v63
	var v66 int64
	_ = v66
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int64
	_ = v72
	var v73 int64
	_ = v73
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v79 int64
	_ = v79
	var v80 int32
	_ = v80
	var v83 int64
	_ = v83
	var v89 int64
	_ = v89
	var v97 int64
	_ = v97
	var v104 int64
	_ = v104
	var v105 int64
	_ = v105
	var v114 int64
	_ = v114
	var v115 int64
	_ = v115
	var v116 int64
	_ = v116
	var v117 int64
	_ = v117
	var v119 int64
	_ = v119
	var v120 int64
	_ = v120
	var v121 int64
	_ = v121
	var v122 int64
	_ = v122
	var v124 int64
	_ = v124
	var v126 int64
	_ = v126
	var v127 int64
	_ = v127
	var v129 int64
	_ = v129
	var v132 int64
	_ = v132
	var v137 int64
	_ = v137
	var v144 int64
	_ = v144
	var v162 int64
	_ = v162
	var v172 int64
	_ = v172
	var v174 int64
	_ = v174
	var v177 int64
	_ = v177
	var v179 int64
	_ = v179
	var v182 int64
	_ = v182
	var v184 int64
	_ = v184
	var v187 int64
	_ = v187
	var v200 int64
	_ = v200
	var v202 int64
	_ = v202
	var v203 int64
	_ = v203
	var v205 int64
	_ = v205
	var v218 int64
	_ = v218
	var v220 int64
	_ = v220
	var v223 int64
	_ = v223
	var v234 int64
	_ = v234
	var v239 int64
	_ = v239
	var v241 int64
	_ = v241
	var v244 int64
	_ = v244
	var v249 int64
	_ = v249
	var v254 int64
	_ = v254
	var v256 int64
	_ = v256
	var v259 int64
	_ = v259
	var v263 int64
	_ = v263
	var v276 int64
	_ = v276
	var v278 int64
	_ = v278
	var v281 int64
	_ = v281
	var v293 int64
	_ = v293
	var v295 int64
	_ = v295
	var v298 int64
	_ = v298
	var v302 int64
	_ = v302
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	v38 = int32(1)
	v40 = base.I64_extend_i32_s(v37 << (uint(v38) % 32))
	v41 = base.I64_extend_i32_s(v37)
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	v44 = base.I64_extend_i32_s(v43)
	v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v48 = base.I64_extend_i32_s(v45 << (uint(v38) % 32))
	v51 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 20, 4)))
	v54 = base.I64_extend_i32_s(v51 << (uint(v38) % 32))
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	v58 = base.I64_extend_i32_s(v55 << (uint(v38) % 32))
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4)))
	v62 = base.I64_extend_i32_s(v61)
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v66 = base.I64_extend_i32_s(v63 << (uint(v38) % 32))
	v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v70 = int32(19)
	v72 = base.I64_extend_i32_s(v69 * v70)
	v73 = base.I64_extend_i32_s(v69)
	v76 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v77 = int32(38)
	v79 = base.I64_extend_i32_s(v76 * v77)
	v80 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 28, 4)))
	v83 = base.I64_extend_i32_s(v80 << (uint(v38) % 32))
	v89 = base.I64_extend_i32_s(v51)
	v97 = base.I64_extend_i32_s(v45)
	v104 = base.I64_extend_i32_s(v80 * v77)
	v105 = base.I64_extend_i32_s(v80)
	v114 = v58*v40 + v97*v97 + v66*v44 + v104*v105 + v72*base.I64_extend_i32_s(v61<<(uint(v38)%32)) + v79*v54
	v115 = int64(33554432)
	v116 = v114 + v115
	v117 = int64(26)
	v119 = v58*v44 + v48*v41 + v89*v66 + v72*v83 + v79*v62 + v116>>(uint(v117)%64)
	v120 = int64(16777216)
	v121 = v119 + v120
	v122 = int64(25)
	v124 = v40*v41 + v44*v48 + v54*v58 + v62*v66 + v72*v73 + v79*v83 + v121>>(uint(v122)%64)
	v126 = v124 + v115
	v127 = int64(4227858432)
	v129 = v124 - v126&v127
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4))) = uint32(v129)
	v132 = base.I64_extend_i32_s(v55)
	v137 = base.I64_extend_i32_s(v61 * v70)
	v144 = base.I64_extend_i32_s(v43 << (uint(v38) % 32))
	v162 = base.I64_extend_i32_s(v63)
	v172 = base.I64_extend_i32_s(v51*v77)*v89 + v162*v162 + v137*v144 + v40*v104 + v72*v48 + v58*v79
	v174 = v172 + v115
	v177 = v54*v137 + v66*v132 + v44*v104 + v72*v40 + v79*v97 + v174>>(uint(v117)%64)
	v179 = v177 + v120
	v182 = v66*v97 + v58*v132 + v137*v62 + v54*v104 + v72*v144 + v79*v40 + v179>>(uint(v122)%64)
	v184 = v182 + v115
	v187 = v182 - v184&v127
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = uint32(v187)
	v200 = v48*v89 + v44*v40 + v58*v62 + v66*v105 + v79*v73 + v126>>(uint(v117)%64)
	v202 = v200 + v120
	v203 = int64(4261412864)
	v205 = v200 - v202&v203
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4))) = uint32(v205)
	v218 = v66*v41 + v58*v97 + v62*v104 + v72*v54 + v79*v44 + v184>>(uint(v117)%64)
	v220 = v218 + v120
	v223 = v218 - v220&v203
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = uint32(v223)
	v234 = base.I64_extend_i32_s(v76)
	v239 = v62*v48 + v44*v44 + v40*v54 + v58*v83 + v66*v73 + v79*v234 + v202>>(uint(v122)%64)
	v241 = v239 + v115
	v244 = v239 - v241&v127
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = uint32(v244)
	v249 = int64(-67108864)
	v254 = v114 - v116&v249 + v220>>(uint(v122)%64)
	v256 = v254 + v115
	v259 = v119 - v121&v203 + int64(base.Ui64(v256)>>(uint(v117)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4))) = uint32(v259)
	v263 = v254 - v256&v127
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = uint32(v263)
	v276 = v40*v62 + v89*v144 + v48*v105 + v58*v73 + v66*v234 + v241>>(uint(v117)%64)
	v278 = v276 + v120
	v281 = v276 - v278&v203
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = uint32(v281)
	v293 = v172 - v174&v249 + v278>>(uint(v122)%64)*int64(19)
	v295 = v293 + v115
	v298 = v177 - v179&v203 + int64(base.Ui64(v295)>>(uint(v117)%64))
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = uint32(v298)
	v302 = v293 - v295&v127
	*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = uint32(v302)
	return
}

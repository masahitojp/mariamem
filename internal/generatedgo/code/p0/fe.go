package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_fe_cmov(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h uint64
	_, _, _, _, _, _ = __sv1, __sv1__h, __sv2, __sv2__h, __sv3, __sv3__h
	mBase := m.M
	_ = mBase
	var v8 int64
	_ = v8
	var v9 int32
	_ = v9
	var v10, v10__h uint64
	_, _ = v10, v10__h
	var v11 int32
	_ = v11
	var v12, v12__h uint64
	_, _ = v12, v12__h
	var v14, v14__h uint64
	_, _ = v14, v14__h
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v22, v22__h uint64
	_, _ = v22, v22__h
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v26 int64
	_ = v26
	v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 8)))
	v9 = int32(0)
	v11 = int32(16)
	v17, v17__h = base.Simd_p_fx55(m, l1, l0, v9-l2)
	v26 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8)))
	__sv2, __sv2__h = base.Simd_p_i64x2_splat(v8 ^ v26)
	__sv3, __sv3__h = base.Simd_p_i64x2_splat(v26)
	__sv1, __sv1__h = base.Simd_p_fx56(m, __sv2, __sv2__h, v17, v17__h, __sv3, __sv3__h)
	base.Simd_p_v128_store64_lane(m, l0, int32(32), v9, __sv1, __sv1__h)
	return
}
func F_fe_cswap(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16, v16__h uint64
	_, _ = v16, v16__h
	var v17 int32
	_ = v17
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v20, v20__h uint64
	_, _ = v20, v20__h
	var v22 int32
	_ = v22
	var v23, v23__h uint64
	_, _ = v23, v23__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v28, v28__h uint64
	_, _ = v28, v28__h
	var v29, v29__h uint64
	_, _ = v29, v29__h
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v46, v46__h uint64
	_, _ = v46, v46__h
	var v49, v49__h uint64
	_, _ = v49, v49__h
	v5 = int32(0)
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4)))
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4)))
	v17 = int32(16)
	v22 = v5 - l2
	v16, v16__h, v18, v18__h, v20, v20__h, v23, v23__h = base.Simd_p_fx52(m, l1, l0, v22)
	v28, v28__h = base.Simd_p_fx53(m, l0, v16, v16__h, v23, v23__h)
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v34 = (v14 ^ v32) & v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4))) = v34 ^ v32
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v39 = (v13 ^ v37) & v22
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4))) = v39 ^ v37
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 36, 4))) = v14 ^ v34
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 32, 4))) = v39 ^ v13
	base.Simd_p_fx54(m, l1, v20, v20__h, v18, v18__h, v23, v23__h, v28, v28__h, v16, v16__h)
	return
}
func F_fe_isnegative(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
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
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v65 int32
	_ = v65
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v71 int32
	_ = v71
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v79 int32
	_ = v79
	var v80 int32
	_ = v80
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v96 int32
	_ = v96
	var v97 int32
	_ = v97
	var v105 int32
	_ = v105
	var v109 int32
	_ = v109
	var v111 int32
	_ = v111
	var v114 int32
	_ = v114
	var v120 int32
	_ = v120
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v127 int32
	_ = v127
	var v128 int32
	_ = v128
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v134 int32
	_ = v134
	var v138 int32
	_ = v138
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v152 int32
	_ = v152
	var v156 int32
	_ = v156
	var v158 int32
	_ = v158
	var v161 int32
	_ = v161
	var v165 int32
	_ = v165
	var v169 int32
	_ = v169
	var v173 int32
	_ = v173
	var v175 int32
	_ = v175
	var v178 int32
	_ = v178
	var v186 int32
	_ = v186
	var v190 int32
	_ = v190
	var v192 int32
	_ = v192
	var v194 int32
	_ = v194
	var v195 int32
	_ = v195
	var v203 int32
	_ = v203
	var v207 int32
	_ = v207
	var v209 int32
	_ = v209
	var v212 int32
	_ = v212
	var v217 int32
	_ = v217
	var v225 int32
	_ = v225
	var v227 int32
	_ = v227
	v3 = m.G0
	v5 = v3 - int32(32)
	m.G0 = v5
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 4)))
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v19 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 20, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 36, 4)))
	v27 = int32(19)
	v31 = int32(25)
	v34 = int32(26)
	v65 = ((v17+(v18+(v19+(v20+(v21+(v22+(v23+(v24+(v25+(v26*v27+int32(16777216))>>(uint(v31)%32))>>(uint(v34)%32))>>(uint(v31)%32))>>(uint(v34)%32))>>(uint(v31)%32))>>(uint(v34)%32))>>(uint(v31)%32))>>(uint(v34)%32))>>(uint(v31)%32))>>(uint(v34)%32)+v26)>>(uint(v31)%32)*v27 + v25
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))) = uint8(v65)
	v67 = int32(16)
	v68 = int32(base.Ui32(v65) >> (uint(v67) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 2, 1))) = uint8(v68)
	v70 = int32(8)
	v71 = int32(base.Ui32(v65) >> (uint(v70) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 1, 1))) = uint8(v71)
	v75 = v24 + v65>>(uint(v34)%32)
	v77 = int32(base.Ui32(v75) >> (uint(int32(14)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 5, 1))) = uint8(v77)
	v79 = int32(6)
	v80 = int32(base.Ui32(v75) >> (uint(v79) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 1))) = uint8(v80)
	v82 = int32(24)
	v84 = int32(3)
	v86 = int32(2)
	v88 = int32(base.Ui32(v65)>>(uint(v82)%32))&v84 | v75<<(uint(v86)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 3, 1))) = uint8(v88)
	v92 = v23 + v75>>(uint(v31)%32)
	v93 = int32(13)
	v94 = int32(base.Ui32(v92) >> (uint(v93) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 1))) = uint8(v94)
	v96 = int32(5)
	v97 = int32(base.Ui32(v92) >> (uint(v96) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 7, 1))) = uint8(v97)
	v105 = v92<<(uint(v84)%32) | int32(base.Ui32(v75&int32(29360128))>>(uint(int32(22))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 6, 1))) = uint8(v105)
	v109 = v22 + v92>>(uint(v34)%32)
	v111 = int32(base.Ui32(v109) >> (uint(int32(11)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 11, 1))) = uint8(v111)
	v114 = int32(base.Ui32(v109) >> (uint(v84) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 10, 1))) = uint8(v114)
	v120 = int32(21)
	v122 = v109<<(uint(v96)%32) | int32(base.Ui32(v92&int32(65011712))>>(uint(v120)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 9, 1))) = uint8(v122)
	v126 = v21 + v109>>(uint(v31)%32)
	v127 = int32(18)
	v128 = int32(base.Ui32(v126) >> (uint(v127) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 15, 1))) = uint8(v128)
	v130 = int32(10)
	v131 = int32(base.Ui32(v126) >> (uint(v130) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 14, 1))) = uint8(v131)
	v134 = int32(base.Ui32(v126) >> (uint(v86) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 13, 1))) = uint8(v134)
	v138 = v20 + v126>>(uint(v34)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 16, 1))) = uint8(v138)
	v146 = v126<<(uint(v79)%32) | int32(base.Ui32(v109&int32(33030144))>>(uint(v27)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 12, 1))) = uint8(v146)
	v149 = int32(base.Ui32(v138) >> (uint(v67) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 18, 1))) = uint8(v149)
	v152 = int32(base.Ui32(v138) >> (uint(v70) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 17, 1))) = uint8(v152)
	v156 = v19 + v138>>(uint(v31)%32)
	v158 = int32(base.Ui32(v156) >> (uint(int32(15)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 21, 1))) = uint8(v158)
	v161 = int32(base.Ui32(v156) >> (uint(int32(7)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 20, 1))) = uint8(v161)
	v165 = int32(1)
	v169 = int32(base.Ui32(v138)>>(uint(v82)%32))&v165 | v156<<(uint(v165)%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 19, 1))) = uint8(v169)
	v173 = v18 + v156>>(uint(v34)%32)
	v175 = int32(base.Ui32(v173) >> (uint(v93) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 24, 1))) = uint8(v175)
	v178 = int32(base.Ui32(v173) >> (uint(v96) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 23, 1))) = uint8(v178)
	v186 = v173<<(uint(v84)%32) | int32(base.Ui32(v156&int32(58720256))>>(uint(int32(23))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 22, 1))) = uint8(v186)
	v190 = v17 + v173>>(uint(v31)%32)
	v192 = int32(base.Ui32(v190) >> (uint(int32(12)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 27, 1))) = uint8(v192)
	v194 = int32(4)
	v195 = int32(base.Ui32(v190) >> (uint(v194) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 26, 1))) = uint8(v195)
	v203 = v190<<(uint(v194)%32) | int32(base.Ui32(v173&int32(31457280))>>(uint(v120)%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 25, 1))) = uint8(v203)
	v207 = v26 + v190>>(uint(v34)%32)
	v209 = int32(base.Ui32(v207) >> (uint(v130) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 30, 1))) = uint8(v209)
	v212 = int32(base.Ui32(v207) >> (uint(v86) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 29, 1))) = uint8(v212)
	v217 = int32(base.Ui32(v207&int32(33292288)) >> (uint(v127) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 31, 1))) = uint8(v217)
	v225 = v207<<(uint(v79)%32) | int32(base.Ui32(v190&int32(66060288))>>(uint(int32(20))%32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 28, 1))) = uint8(v225)
	v227 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 0, 1))))
	m.G0 = v5 + int32(32)
	return v227 & int32(1)
}
func F_fe_pow22523(m *base.Module, l0 int32, l1 int32) {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v483 int32
	_ = v483
	var v486 int32
	_ = v486
	var v488 int32
	_ = v488
	var v743 int32
	_ = v743
	v5 = m.G0
	v7 = v5 - int32(144)
	m.G0 = v7
	v10 = v7 + int32(96)
	F_fe_sq(m, v10, l1)
	v13 = v7 + int32(48)
	F_fe_sq(m, v13, v10)
	F_fe_sq(m, v13, v13)
	F_fe_mul(m, v13, l1, v13)
	F_fe_mul(m, v10, v10, v13)
	F_fe_sq(m, v10, v10)
	F_fe_mul(m, v10, v13, v10)
	F_fe_sq(m, v13, v10)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_mul(m, v10, v13, v10)
	F_fe_sq(m, v13, v10)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_mul(m, v13, v13, v10)
	F_fe_sq(m, v7, v13)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_sq(m, v7, v7)
	F_fe_mul(m, v13, v7, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_mul(m, v10, v13, v10)
	F_fe_sq(m, v13, v10)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_sq(m, v13, v13)
	F_fe_mul(m, v13, v13, v10)
	F_fe_sq(m, v7, v13)
	v483 = int32(99)
	for {
		F_fe_sq(m, v7, v7)
		v486 = v483 - int32(1)
		if v486 != 0 {
			v483 = v486
			continue
		} else {
			break
		}
		break
	}
	v488 = v7 + int32(48)
	F_fe_mul(m, v488, v7, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	F_fe_sq(m, v488, v488)
	v743 = v7 + int32(96)
	F_fe_mul(m, v743, v488, v743)
	F_fe_sq(m, v743, v743)
	F_fe_sq(m, v743, v743)
	F_fe_mul(m, l0, v743, l1)
	m.G0 = v7 + int32(144)
	return
}

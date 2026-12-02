package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_hasher_base31_hash_byte(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v4 int64
	_ = v4
	v4 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(l1) + v4*int64(31)
	return
}
func F_my_hasher_mysql5x(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v4, v4__h uint64
	_, _ = v4, v4__h
	var v9, v9__h uint64
	_, _ = v9, v9__h
	v3 = int32(0)
	base.Simd_p_fx328(m, l0)
	return
}
func F_my_hasher_mysql5x_finalize(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v2 int64
	_ = v2
	v2 = int64(*(*uint32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))))
	return v2
}
func F_my_hasher_xxh32_finalize(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v47 int32
	_ = v47
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v78 int32
	_ = v78
	var v84 int32
	_ = v84
	var v85 int32
	_ = v85
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v94 int32
	_ = v94
	var v95 int32
	_ = v95
	var v96 int32
	_ = v96
	var v104 int32
	_ = v104
	var v106 int32
	_ = v106
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v118 int32
	_ = v118
	var v122 int32
	_ = v122
	var v125 int32
	_ = v125
	var v127 int32
	_ = v127
	var v130 int32
	_ = v130
	var v131 int32
	_ = v131
	var v133 int32
	_ = v133
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v145 int32
	_ = v145
	var v146 int32
	_ = v146
	var v149 int32
	_ = v149
	var v154 int32
	_ = v154
	var v161 int32
	_ = v161
	var v166 int32
	_ = v166
	var v182 int32
	_ = v182
	var v186 int32
	_ = v186
	var v189 int64
	_ = v189
	var v191 int64
	_ = v191
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 28, 4)))
	v9 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v9 != 0 {
		v11 = v8 + int32(24)
		v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 4, 4)))
		if v12 != 0 {
			v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 12, 4)))
			v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 8, 4)))
			v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 20, 4)))
			v31 = base.I32_rotl(v13, int32(7)) + base.I32_rotl(v16, int32(1)) + base.I32_rotl(v20, int32(12)) + base.I32_rotl(v24, int32(18))
		} else {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 16, 4)))
			v31 = v28 + int32(374761393)
		}
		v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 4)))
		v33 = v31 + v32
		v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 40, 4)))
		v36 = v34 & int32(15)
		if base.Ui32(v36) < base.Ui32(int32(4)) {
			v94 = v36
			v95 = v33
			v96 = v11
		} else {
			v39 = int32(4)
			v40 = v36 - v39
			if v40&v39 == int32(0) {
				v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 24, 4)))
				v55 = v40
				v56 = base.I32_rotl(v47*int32(-1028477379)+v33, int32(17)) * int32(668265263)
				v57 = v8 + int32(28)
			} else {
				v55 = v36
				v56 = v33
				v57 = v11
			}
			if base.Ui32(v40) < base.Ui32(int32(4)) {
				v94 = v40
				v95 = v56
				v96 = v57
			} else {
				v63 = v55
				v64 = v56
				v65 = v57
				for {
					v69 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65+int32(4))), 0, 4)))
					v70 = int32(-1028477379)
					v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v65)), 0, 4)))
					v76 = int32(17)
					v78 = int32(668265263)
					v84 = base.I32_rotl(v69*v70+base.I32_rotl(v72*v70+v64, v76)*v78, v76) * v78
					v85 = int32(8)
					v86 = v65 + v85
					v88 = v63 - v85
					if base.Ui32(int32(3)) < base.Ui32(v88) {
						v63 = v88
						v64 = v84
						v65 = v86
						continue
					} else {
						break
					}
					break
				}
				v94 = v88
				v95 = v84
				v96 = v86
			}
		}
		if v94 == int32(0) {
			v154 = v95
		} else {
			if v94&int32(1) == int32(0) {
				v116 = v95
				v117 = v94
				v118 = v96
			} else {
				v104 = int32(1)
				v106 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v96)), 0, 1))))
				v116 = base.I32_rotl(v106*int32(374761393)+v95, int32(11)) * int32(-1640531535)
				v117 = v94 - v104
				v118 = v96 + v104
			}
			if v94 == int32(1) {
				v154 = v116
			} else {
				v122 = v118
				v125 = v116
				v127 = v117
				for {
					v130 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122+int32(1))), 0, 1))))
					v131 = int32(374761393)
					v133 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v122)), 0, 1))))
					v137 = int32(11)
					v139 = int32(-1640531535)
					v145 = base.I32_rotl(v130*v131+base.I32_rotl(v133*v131+v125, v137)*v139, v137) * v139
					v146 = int32(2)
					v149 = v127 - v146
					if v149 != 0 {
						v122 = v122 + v146
						v125 = v145
						v127 = v149
						continue
					} else {
						break
					}
					break
				}
				v154 = v145
			}
		}
		v161 = (int32(base.Ui32(v154)>>(uint(int32(15))%32)) ^ v154) * int32(-2048144777)
		v166 = (int32(base.Ui32(v161)>>(uint(int32(13))%32)) ^ v161) * int32(-1028477379)
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = base.I64_extend_i32_u(int32(base.Ui32(v166)>>(uint(int32(16))%32)) ^ v166)
	} else {
	}
	if v8 == int32(0) {
	} else {
		v182 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18771928, 0, 4)))
		if v182 == int32(0) {
		} else {
			v186 = F_malloc_usable_size(m, v8)
			mBase = m.M
			v189 = base.AtomicRmwSub64(m, int32(0), int32(18829328), base.I64_extend_i32_u(v186))
		}
	}
	F_dlfree(m, v8)
	mBase = m.M
	v191 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8)))
	return v191
}

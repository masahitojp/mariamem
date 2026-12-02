package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_lf_dynarray_init(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3, v3__h uint64
	_, _ = v3, v3__h
	v3, v3__h = 0x0, 0x0
	base.Simd_p_v128_store(m, l0, int32(0), v3, v3__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4))) = l1
	return
}
func F_lf_dynarray_value(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v50 int32
	_ = v50
	var v51 int32
	_ = v51
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	var v65 int32
	_ = v65
	var v72 int32
	_ = v72
	var v76 int32
	_ = v76
	var v77 int32
	_ = v77
	var v82 int32
	_ = v82
	var v85 int32
	_ = v85
	v12 = int32(0)
	v13 = int32(4)
	for {
		v17 = v13 - int32(1)
		v21 = v12 - int32(4)
		v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12+int32(16001084))), 0, 4)))
		if base.Ui32(l1) < base.Ui32(v22) {
			v12 = v21
			v13 = v17
			continue
		} else {
			break
		}
		break
	}
	v24 = l1 - v22
	v27 = l0 + v21 + int32(16)
	if v17 <= int32(0) {
		v72 = v24
		v76 = v27
		v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
		if v77 == int32(0) {
			return int32(0)
		} else {
			v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
			v85 = v77 + v82*v72
			return v85
		}
	} else {
		v30 = int32(0)
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
		if v31 == v30 {
			v85 = v30
			return v85
		} else {
			v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(16001104))), 0, 4)))
			v37 = base.I32_div_u_s(v24, v36)
			v39 = v24 - v37*v36
			v42 = v31 + v37<<(uint(int32(2))%32)
			if v21 == int32(-12) {
				v72 = v39
				v76 = v42
				v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
				if v77 == int32(0) {
					return int32(0)
				} else {
					v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
					v85 = v77 + v82*v72
					return v85
				}
			} else {
				v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v42)), 0, 4)))
				if v45 == int32(0) {
					v85 = v30
					return v85
				} else {
					v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(16001100))), 0, 4)))
					v51 = base.I32_div_u_s(v39, v50)
					v53 = v39 - v51*v50
					v56 = v45 + v51<<(uint(int32(2))%32)
					if v17 < int32(3) {
						v72 = v53
						v76 = v56
						v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
						if v77 == int32(0) {
							return int32(0)
						} else {
							v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
							v85 = v77 + v82*v72
							return v85
						}
					} else {
						v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56)), 0, 4)))
						if v59 == int32(0) {
							v85 = v30
							return v85
						} else {
							v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21+int32(16001096))), 0, 4)))
							v65 = base.I32_div_u_s(v53, v64)
							v72 = v53 - v65*v64
							v76 = v59 + v65<<(uint(int32(2))%32)
							v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v76)), 0, 4)))
							if v77 == int32(0) {
								return int32(0)
							} else {
								v82 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
								v85 = v77 + v82*v72
								return v85
							}
						}
					}
				}
			}
		}
	}
}

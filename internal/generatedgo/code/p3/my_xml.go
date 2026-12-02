package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_xml_error_lineno(m *base.Module, l0 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v20 int32
	_ = v20
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v32, v32__h uint64
	_, _ = v32, v32__h
	var v33 int32
	_ = v33
	var v36 int32
	_ = v36
	var v39, v39__h uint64
	_, _ = v39, v39__h
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	v2 = int32(0)
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 288, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 292, 4)))
	if base.Ui32(v9) <= base.Ui32(v8) {
		v68 = v2
	} else {
		v11 = v9 - v8
		if base.Ui32(v11) < base.Ui32(int32(4)) {
			v46 = v8
			v47 = v2
			v53 = v46
			v54 = v47
			for {
				v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
				v63 = v54 + base.B2i32(v60 == int32(10))
				v65 = v53 + int32(1)
				if v65 != v9 {
					v53 = v65
					v54 = v63
					continue
				} else {
					break
				}
				break
			}
			v68 = v63
		} else {
			v15 = v11 & int32(-4)
			v18 = v15
			v19, v19__h = 0x0, 0x0
			v20 = v8
			for {
				v32, v32__h = base.Simd_p_fx291(m, v20, v19, v19__h, 0xa0a0a0a0a0a0a0a, 0xa0a0a0a0a0a0a0a, 0x100000001, 0x100000001)
				v33 = int32(4)
				v36 = v18 - v33
				if v36 != 0 {
					v18 = v36
					v19, v19__h = v32, v32__h
					v20 = v20 + v33
					continue
				} else {
					break
				}
				break
			}
			v39, v39__h = base.Simd_p_fx96(m, v32, v32__h)
			__sv1, __sv1__h = base.Simd_p_fx97(m, v39, v39__h)
			v44 = base.Simd_p_i32x4_extract_lane(__sv1, __sv1__h, int32(0))
			if v11 == v15 {
				v68 = v44
			} else {
				v46 = v8 + v15
				v47 = v44
				v53 = v46
				v54 = v47
				for {
					v60 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 0, 1))))
					v63 = v54 + base.B2i32(v60 == int32(10))
					v65 = v53 + int32(1)
					if v65 != v9 {
						v53 = v65
						v54 = v63
						continue
					} else {
						break
					}
					break
				}
				v68 = v63
			}
		}
	}
	return v68
}

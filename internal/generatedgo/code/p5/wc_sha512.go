package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_Sha512_224Final(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v14 int32
	_ = v14
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v18, v18__h uint64
	_, _ = v18, v18__h
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	var v33, v33__h uint64
	_, _ = v33, v33__h
	var v36 int32
	_ = v36
	v4 = int32(-173)
	if l0 == int32(0) {
		v36 = v4
	} else {
		if l1 == int32(0) {
			v36 = v4
		} else {
			v9 = F_Sha512Final(m, l0)
			mBase = m.M
			if v9 != 0 {
				v36 = v9
			} else {
				v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 24, 4))) = v10
				v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 8))) = v12
				v14 = int32(0)
				v18, v18__h = 0x3f9d85a86a1d36c8, 0x1112e6ad91d692a1
				v21, v21__h = 0xf6d2b697bd44da8, 0x77e36f7304c48942
				v24, v24__h = 0x8c3d37c819544da2, 0x73e1996689dcd4d6
				v27, v27__h = 0x1dfab7ae32ff9c82, 0x679dd514582f9fcf
				base.Simd_p_fx373(m, l0, l1, v18, v18__h, v21, v21__h, v24, v24__h, v27, v27__h)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 192, 4))) = v14
				v33, v33__h = 0x0, 0x0
				base.Simd_p_v128_store(m, l0, int32(200), v33, v33__h)
				v36 = v14
			}
		}
	}
	return v36
}

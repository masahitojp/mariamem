package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN8MDL_lock19lf_hash_initializerEP10st_lf_hashPvPKv(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	if v4 != 0 {
		v5 = int32(8)
		base.MemoryCopy(m, l1+v5, l2+v5, v4)
	} else {
	}
	v10 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))) = uint16(v10)
	v12 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 2))))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 2))) = uint16(v12)
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 4, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4))) = v14
	v18 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 8, 1))))
	if v18 == int32(1) {
		v21 = int32(18769536)
	} else {
		v21 = int32(18769540)
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 632, 4))) = v21
	return
}
func F__ZN8MDL_lock20lf_alloc_constructorEPh(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3, v3__h uint64
	_, _ = v3, v3__h
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v27 int32
	_ = v27
	var v31 int32
	_ = v31
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	v2 = int32(0)
	v3, v3__h = 0x0, 0x0
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16003488, 0, 4)))
	v8 = l0 + v7
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 496, 8))) = int64(0)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 492, 2))) = uint16(v2)
	base.Simd_p_v128_store(m, v8, int32(504), v3, v3__h)
	base.Simd_p_v128_store(m, v8, int32(520), v3, v3__h)
	base.Simd_p_v128_store(m, v8, int32(536), v3, v3__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 632, 4))) = v2
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 560, 2))) = uint16(v2)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 480, 4))) = v2
	v27 = v8 + int32(484)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 488, 4))) = v27
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 484, 4))) = v27
	v31 = v8 + int32(552)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 556, 4))) = v31
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 552, 4))) = v31
	base.MemoryFill(m, v8+int32(564), v2, int32(66))
	v40 = v8 + int32(396)
	v41 = int32(0)
	v42 = F_pthread_mutex_init(m, v40, v41)
	mBase = m.M
	v45 = F_pthread_cond_init(m, v8+int32(420))
	mBase = m.M
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 80, 1))) = uint8(v41)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v40)), 72, 8))) = int64(0)
	return
}

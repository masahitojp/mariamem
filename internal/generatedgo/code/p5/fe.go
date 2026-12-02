package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_fe_0(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2, v2__h uint64
	_, _ = v2, v2__h
	v2, v2__h = 0x0, 0x0
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 32, 8))) = int64(0)
	base.Simd_p_v128_store(m, l0, int32(16), v2, v2__h)
	base.Simd_p_v128_store(m, l0, int32(0), v2, v2__h)
	return
}
func F_fe_sub(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	var v8 int32
	_ = v8
	var v9, v9__h uint64
	_, _ = v9, v9__h
	var v11, v11__h uint64
	_, _ = v11, v11__h
	var v12 int32
	_ = v12
	var v13, v13__h uint64
	_, _ = v13, v13__h
	var v15, v15__h uint64
	_, _ = v15, v15__h
	var v16 int32
	_ = v16
	var v17, v17__h uint64
	_, _ = v17, v17__h
	var v19, v19__h uint64
	_, _ = v19, v19__h
	var v24, v24__h uint64
	_, _ = v24, v24__h
	var v27, v27__h uint64
	_, _ = v27, v27__h
	v8 = int32(0)
	v9, v9__h = base.Simd_p_v128_load_rng(m, l2, v8, int32(0), int32(32))
	v11, v11__h = base.Simd_p_v128_load_rng(m, l1, v8, int32(0), int32(32))
	v12 = int32(16)
	v13, v13__h = base.Simd_p_v128_load_nc(m, l2, v12)
	v15, v15__h = base.Simd_p_v128_load_nc(m, l1, v12)
	v16 = int32(32)
	v17, v17__h = base.Simd_p_v128_load64_zero(m, l1, v16)
	v19, v19__h = base.Simd_p_v128_load64_zero(m, l2, v16)
	__sv1, __sv1__h = base.Simd_p_i32x4_sub(v17, v17__h, v19, v19__h)
	base.Simd_p_v128_store64_lane(m, l0, v16, v8, __sv1, __sv1__h)
	base.Simd_p_fx517(m, l0, v15, v15__h, v13, v13__h, v11, v11__h, v9, v9__h)
	return
}

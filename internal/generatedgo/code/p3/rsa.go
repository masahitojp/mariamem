package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_RsaDec(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	var __sv1, __sv1__h uint64
	_, _ = __sv1, __sv1__h
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v23 int32
	_ = v23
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
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v48 int32
	_ = v48
	var v54 int32
	_ = v54
	v8 = m.G0
	v10 = v8 - int32(16)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4))) = v12
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 132, 4)))
	v16 = int32(-173)
	if l5 == int32(0) {
		v23 = v16
	} else {
		if v14 == int32(0) {
			v23 = v16
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l5)), 16500, 4))) = v14
			v23 = int32(0)
		}
	}
	if v23 == int32(0) {
		v28 = F_wc_RsaPrivateDecryptInline(m, l1, l2, v10+int32(12), l5)
		mBase = m.M
		v31 = m.ExcPending
		if v31 != 0 {
			return int32(0)
		} else {
			v32 = int32(1)
			v33 = v28 - v32
			v34 = int32(31)
			v37 = int32(base.Ui32(v33)>>(uint(v34)%32)) - v32
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v28 & v37
			v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
			v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 12, 4)))
			v48 = int32(0)
			__sv1, __sv1__h = base.Simd_p_fx503(m, v40^v41, v37, v40)
			base.Simd_p_v128_store32_lane(m, l3, v48, v48, __sv1, __sv1__h)
			v54 = v28 & (v33 >> (uint(v34) % 32))
			m.G0 = v10 + int32(16)
			return v54
		}
	} else {
		v54 = v23
		m.G0 = v10 + int32(16)
		return v54
	}
}

package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_GetNameHash(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6, v6__h uint64
	_, _ = v6, v6__h
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v55 int32
	_ = v55
	v5 = int32(0)
	v6, v6__h = 0x0, 0x0
	v7 = m.G0
	v9 = v7 + int32(-64)
	m.G0 = v9
	base.Simd_p_v128_store(m, v9, int32(16), v6, v6__h)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 48, 8))) = int64(0)
	base.Simd_p_v128_store(m, v9, int32(32), v6, v6__h)
	base.Simd_p_v128_store(m, v9, v5, v6, v6__h)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 16, 4))) = int32(21)
	v25 = F_GetASN_Items(m, int32(15942288), v9, int32(2), v5, l0, l1, l3)
	mBase = m.M
	if v25 == v5 {
		v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 28, 4)))
		v29 = l0 + v28
		v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 36, 4)))
		v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 32, 4)))
		v34 = int32(0)
		v36 = m.G0
		v38 = v36 - int32(112)
		m.G0 = v38
		v42 = F_wc_InitSha_ex(m, v38, v34, int32(-2))
		mBase = m.M
		if v42 == v34 {
			v45 = F_wc_ShaUpdate(m, v38, v29, v30+(v31-v29))
			mBase = m.M
			if v45 == int32(0) {
				v48 = F_wc_ShaFinal(m, v38, l2)
				mBase = m.M
				v49 = v48
			} else {
				v49 = v45
			}
			v50 = v49
		} else {
			v50 = v42
		}
		m.G0 = v38 + int32(112)
		v55 = v50
	} else {
		v55 = v25
	}
	m.G0 = v9 - int32(-64)
	return v55
}

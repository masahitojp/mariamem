package p6

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wc_Sha512_256GetHash(m *base.Module, l0 int32, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v21, v21__h uint64
	_, _ = v21, v21__h
	var v24 int32
	_ = v24
	var v25, v25__h uint64
	_, _ = v25, v25__h
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v5 = m.G0
	v7 = v5 - int32(224)
	m.G0 = v7
	v9 = int32(-173)
	if l0 == int32(0) {
		v29 = v9
	} else {
		if l1 == int32(0) {
			v29 = v9
		} else {
			v14 = base.AtomicFence(m)
			base.MemoryCopy(m, v7, l0, int32(224))
			v17 = F_Sha512Final(m, v7)
			if v17 == int32(0) {
				v20 = int32(16)
				v24 = int32(0)
				base.Simd_p_fx42(m, v7, l1)
			} else {
			}
			v28 = base.AtomicFence(m)
			v29 = v17
		}
	}
	m.G0 = v7 + int32(224)
	return v29
}

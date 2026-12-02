package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_OPENSSL_hexchar2int(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	v4 = l0 - int32(48)
	if base.Ui32(int32(10)) <= base.Ui32(v4&int32(255)) {
		if base.Ui32((l0-int32(65))&int32(255)) <= base.Ui32(int32(5)) {
			return base.I32_extend8_s(l0 - int32(55))
		} else {
			if base.Ui32(int32(6)) <= base.Ui32((l0-int32(97))&int32(255)) {
				v28 = int32(-1)
			} else {
				v28 = l0 - int32(87)
			}
			v29 = v28
			return base.I32_extend8_s(v29)
		}
	} else {
		v29 = v4
		return base.I32_extend8_s(v29)
	}
}

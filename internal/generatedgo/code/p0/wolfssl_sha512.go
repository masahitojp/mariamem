package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_SHA512_Transform(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	v3 = F_wc_Sha512Transform(m, l0, l1)
	return base.B2i32(v3 == int32(0))
}

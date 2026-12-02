package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_OPENSSL_init_ssl(m *base.Module, l0 int64, l1 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v5 = F_wolfSSL_Init(m)
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 == int32(1) {
			v11 = int32(1)
		} else {
			v11 = int32(-1)
		}
		return v11
	}
}

package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_OPENSSL_INIT_new(m *base.Module) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_wolfSSL_Malloc(m, int32(4))
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}

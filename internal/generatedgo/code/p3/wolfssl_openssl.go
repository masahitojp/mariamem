package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_OPENSSL_malloc(m *base.Module, l0 int32) int32 {
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	v2 = F_wolfSSL_Malloc(m, l0)
	v5 = m.ExcPending
	if v5 != 0 {
		return int32(0)
	} else {
		return v2
	}
}
func F_wolfSSL_OpenSSL_version(m *base.Module) int32 {
	return int32(8819989)
}

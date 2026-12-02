package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_RAND_egd(m *base.Module, l0 int32) int32 {
	return int32(-1)
}
func F_wolfSSL_RAND_load_file(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	if l1 == int32(-1) {
		v6 = int32(1024)
	} else {
		v6 = l1
	}
	return v6
}

package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_default_malloc(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F___wrap_malloc(m, l0)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}

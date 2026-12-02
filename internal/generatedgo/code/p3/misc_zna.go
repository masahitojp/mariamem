package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZnamSt11align_val_t(m *base.Module, l0 int32, l1 int32) int32 {
	var v3 int32
	_ = v3
	var v6 int32
	_ = v6
	v3 = F__ZnwmSt11align_val_t(m, l0, l1)
	v6 = m.ExcPending
	if v6 != 0 {
		return int32(0)
	} else {
		return v3
	}
}

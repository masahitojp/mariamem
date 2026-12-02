package p4

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_finish_client_errs(m *base.Module) {
	var v4 int32
	_ = v4
	F_my_error_unregister(m, int32(2000), int32(2061))
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}

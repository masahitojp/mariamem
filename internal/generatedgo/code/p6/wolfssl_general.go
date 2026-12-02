package p6

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_GENERAL_NAME_free(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	if l0 != 0 {
		F_wolfSSL_GENERAL_NAME_type_free(m, l0)
		v3 = m.ExcPending
		if v3 != 0 {
			return
		} else {
			F_wolfSSL_Free(m, l0)
			v5 = m.ExcPending
			if v5 != 0 {
				return
			} else {
				return
			}
		}
	} else {
		return
	}
}

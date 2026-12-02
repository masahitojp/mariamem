package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_ERR_dump_errors_fp(m *base.Module, l0 int32) {
	var v3 int32
	_ = v3
	F_wc_ERR_print_errors_fp(m, l0)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}
func F_wolfSSL_ERR_peek_error(m *base.Module) int32 {
	var v1 int32
	_ = v1
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	v1 = int32(0)
	v8 = F_wc_PeekErrorNodeLineData(m, v1, v1, v1, v1, int32(725))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		if v8 == int32(162) {
			v14 = int32(150995451)
		} else {
			v14 = v8
		}
		return v14
	}
}
func F_wolfSSL_ERR_peek_error_line_data(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v7 = F_wc_PeekErrorNodeLineData(m, l0, l1, l2, l3, int32(725))
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 == int32(162) {
			v13 = int32(150995451)
		} else {
			v13 = v7
		}
		return v13
	}
}
func F_wolfSSL_ERR_remove_state(m *base.Module, l0 int32) {
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	v2 = F_wc_ERR_remove_state(m)
	v3 = m.ExcPending
	if v3 != 0 {
		return
	} else {
		return
	}
}

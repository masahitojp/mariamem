package p4

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_wolfSSL_ERR_GET_LIB(m *base.Module, l0 int32) int32 {
	var v3 int32
	_ = v3
	v3 = l0 & int32(16777215)
	switch v3 - int32(507) {
	case 0, 1, 2, 3:
		return int32(9)
	case 4:
		return int32(12)
	case 5, 6, 7, 8:
		return int32(11)
	default:
		if v3 == int32(306) {
			return int32(20)
		} else {
			if v3 != int32(162) {
				return int32(0)
			} else {
				return int32(9)
			}
		}
	}
}
func F_wolfSSL_ERR_GET_REASON(m *base.Module, l0 int32) int32 {
	var v4 int32
	_ = v4
	var v9 int32
	_ = v9
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	v4 = int32(0) - l0
	if base.Ui32(l0-int32(1000)) < base.Ui32(int32(9)) {
		v9 = v4
	} else {
		v9 = l0
	}
	if base.Ui32(l0-int32(97)) < base.Ui32(int32(203)) {
		v14 = v4
	} else {
		v14 = v9
	}
	if base.Ui32(l0-int32(301)) < base.Ui32(int32(217)) {
		v19 = v4
	} else {
		v19 = v14
	}
	return v19
}
func F_wolfSSL_ERR_func_error_string(m *base.Module, l0 int32) int32 {
	return int32(8953178)
}

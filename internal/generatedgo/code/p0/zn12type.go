package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN12Type_handler17blob_type_handlerEj(m *base.Module, l0 int32) int32 {
	var v14 int32
	_ = v14
	if base.Ui32(l0) < base.Ui32(int32(256)) {
		return int32(18770100)
	} else {
		if base.Ui32(l0) < base.Ui32(int32(65536)) {
			return int32(18770136)
		} else {
			if base.Ui32(l0) < base.Ui32(int32(16777216)) {
				v14 = int32(18770112)
			} else {
				v14 = int32(18770124)
			}
			return v14
		}
	}
}

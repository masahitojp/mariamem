package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_net_length_size(m *base.Module, l0 int64) int32 {
	var v14 int32
	_ = v14
	if base.Ui64(l0) < base.Ui64(int64(251)) {
		return int32(1)
	} else {
		if base.Ui64(l0) < base.Ui64(int64(65536)) {
			return int32(3)
		} else {
			if base.Ui64(l0) < base.Ui64(int64(16777216)) {
				v14 = int32(4)
			} else {
				v14 = int32(9)
			}
			return v14
		}
	}
}

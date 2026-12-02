package p3

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_my_charlen_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v9 int32
	_ = v9
	v5 = int32(2)
	if base.Ui32(l2) < base.Ui32(l1+v5) {
		v9 = int32(-102)
	} else {
		v9 = v5
	}
	return v9
}

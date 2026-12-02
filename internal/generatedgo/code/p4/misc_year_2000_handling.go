package p4

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_year_2000_handling(m *base.Module, l0 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = l0 + int32(1900)
	if base.Ui32(v5) < base.Ui32(int32(1970)) {
		v8 = l0 + int32(2000)
	} else {
		v8 = v5
	}
	return v8
}

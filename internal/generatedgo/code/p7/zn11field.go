package p7

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN11Field_float5storeExb(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var v6 float64
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	if l2 != 0 {
		v6 = base.F64_convert_i64_u(l1)
	} else {
		v6 = base.F64_convert_i64_s(l1)
	}
	v7 = F__ZN11Field_float5storeEd(m, l0, v6)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		return v7
	}
}

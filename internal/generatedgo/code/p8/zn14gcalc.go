package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN14Gcalc_function17reserve_op_bufferEj(m *base.Module, l0 int32, l1 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F__ZN13Binary_string7reserveEmm(m, l0+int32(28), l1<<(uint(int32(2))%32), int32(512))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}

package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_logger_vprintf(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v19 int32
	_ = v19
	v5 = m.G0
	v6 = int32(1024)
	v7 = v5 - v6
	m.G0 = v7
	v11 = F_my_vsnprintf(m, v7, v6, l1, l2)
	v14 = m.ExcPending
	if v14 != 0 {
		return int32(0)
	} else {
		if base.Ui32(int32(1023)) <= base.Ui32(v11) {
			v17 = int32(1023)
		} else {
			v17 = v11
		}
		v18 = F_logger_write(m, l0, v7, v17)
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			m.G0 = v7 + int32(1024)
			return v18
		}
	}
}

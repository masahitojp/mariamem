package p6

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZThn8_N13MYSQL_BIN_LOG17generate_new_nameEPcmPKcm(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F__ZN13MYSQL_BIN_LOG17generate_new_nameEPcmPKcm(m, l0-int32(8), l1, l2, l3, l4)
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}

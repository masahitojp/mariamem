package p8

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F_my_wildcmp_mb2_or_mb4_general_ci(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_mb2_or_mb4_general_ci_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}
func F_my_wildcmp_mb_bin(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	v10 = F_my_wildcmp_mb_bin_impl(m, l0, l1, l2, l3, l4, l5, l6, l7, int32(1))
	v13 = m.ExcPending
	if v13 != 0 {
		return int32(0)
	} else {
		return v10
	}
}

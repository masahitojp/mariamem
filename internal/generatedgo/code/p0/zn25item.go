package p0

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZN25Item_cache_str_for_nullif22safe_charset_converterEP3THDPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	v4 = F__ZN4Item22safe_charset_converterEP3THDPK15charset_info_st(m, l0, l1, l2)
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		return v4
	}
}

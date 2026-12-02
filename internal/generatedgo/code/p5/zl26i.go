package p5

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZL26i_s_fts_being_deleted_fillP3THDP10TABLE_LISTP4Item(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v5 = F__ZL28i_s_fts_deleted_generic_fillP3THDP10TABLE_LISTm(m, l0, l1, int32(1))
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v5
	}
}

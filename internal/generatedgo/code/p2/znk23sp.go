package p2

import base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"

func F__ZNK23Sp_handler_package_spec24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v7 = F__ZNK10Sp_handler19db_find_routine_auxEP3THDPK23Database_qualified_nameP5TABLE(m, l0, l3, l2)
	v10 = m.ExcPending
	if v10 != 0 {
		return int32(0)
	} else {
		if v7 != 0 {
			v18 = int32(-1)
			return v18
		} else {
			v12 = F__ZNK10Sp_handler24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name(m, int32(18561416), l1, l2, l3)
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				if v12 < int32(-1) {
					v18 = v12
					return v18
				} else {
					v16 = F__ZNK10Sp_handler24sp_find_and_drop_routineEP3THDP5TABLEPK23Database_qualified_name(m, l0, l1, l2, l3)
					v17 = m.ExcPending
					if v17 != 0 {
						return int32(0)
					} else {
						v18 = v16
						return v18
					}
				}
			}
		}
	}
}

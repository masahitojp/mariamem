package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK37Func_handler_date_add_interval_string8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v8 = m.G0
	v10 = v8 - int32(48)
	m.G0 = v10
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 4)))
	v16 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1884, 1))))
	if v16&int32(4) != 0 {
		v19 = int32(64)
	} else {
		v19 = int32(32)
	}
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 332, 4)))
	v22 = m.T0[v21].(func(*base.Module, int32, int32, int32, int32) int32)(m, v13, l1, l3, v19)
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		return int32(0)
	} else {
		if v22 == int32(0) {
			v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 32, 4)))
			if v28 == int32(2) {
				v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
				v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
				v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
				v42 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v40, v41, v10)
				mBase = m.M
				v43 = m.ExcPending
				if v43 != 0 {
					return int32(0)
				} else {
					if v42 != 0 {
						v53 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v53)
						m.G0 = v10 + int32(48)
						return v53
					} else {
						if v37&int32(1) != 0 {
							v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))))
							v48 = v46 ^ int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))) = uint8(v48)
						} else {
						}
						v51 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v41, v10, int32(1))
						mBase = m.M
						v52 = m.ExcPending
						if v52 != 0 {
							return int32(0)
						} else {
							v53 = v51
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v53)
							m.G0 = v10 + int32(48)
							return v53
						}
					}
				}
			} else {
				v32 = F__Z20check_date_with_warnP3THDPK13st_mysql_time16date_conv_mode_t25enum_mysql_timestamp_type(m, l1, l3, int32(25165824))
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 == int32(0) {
						v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 136, 1))))
						v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
						v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 4, 4)))
						v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 132, 4)))
						v42 = F__Z18get_interval_valueP3THDP4Item13interval_typeP8INTERVAL(m, l1, v40, v41, v10)
						mBase = m.M
						v43 = m.ExcPending
						if v43 != 0 {
							return int32(0)
						} else {
							if v42 != 0 {
								v53 = int32(1)
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v53)
								m.G0 = v10 + int32(48)
								return v53
							} else {
								if v37&int32(1) != 0 {
									v46 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))))
									v48 = v46 ^ int32(1)
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 40, 1))) = uint8(v48)
								} else {
								}
								v51 = F__Z17date_add_intervalP3THDP13st_mysql_time13interval_typeRK8INTERVALb(m, l1, l3, v41, v10, int32(1))
								mBase = m.M
								v52 = m.ExcPending
								if v52 != 0 {
									return int32(0)
								} else {
									v53 = v51
									*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v53)
									m.G0 = v10 + int32(48)
									return v53
								}
							}
						}
					} else {
						v53 = int32(1)
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v53)
						m.G0 = v10 + int32(48)
						return v53
					}
				}
			}
		} else {
			v53 = int32(1)
			*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 74, 1))) = uint8(v53)
			m.G0 = v10 + int32(48)
			return v53
		}
	}
}
func F__ZNK37Func_handler_str_to_date_datetime_sec8get_dateEP3THDP17Item_handled_funcP13st_mysql_time11date_mode_t(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v12 int32
	_ = v12
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 880, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l2, l1, l3, l4, int32(1))
	mBase = m.M
	v12 = m.ExcPending
	if v12 != 0 {
		return int32(0)
	} else {
		return v9
	}
}

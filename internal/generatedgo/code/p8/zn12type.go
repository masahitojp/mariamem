package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Type_handler15handler_by_nameEP3THDRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v31 int32
	_ = v31
	v5 = F__Z19plugin_lock_by_nameP3THDPK25st_mysql_const_lex_stringi(m, l0, l1, int32(10))
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		if v5 != 0 {
			v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 8, 4)))
			v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4)))
			v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
			F__Z13plugin_unlockP3THDP13st_plugin_int(m, l0, v5)
			mBase = m.M
			v13 = m.ExcPending
			if v13 != 0 {
				return int32(0)
			} else {
				return v11
			}
		} else {
			v15 = F__Z40Type_collection_geometry_handler_by_nameRK25st_mysql_const_lex_string(m, l1)
			mBase = m.M
			v16 = m.ExcPending
			if v16 != 0 {
				return int32(0)
			} else {
				if v15 != 0 {
					v31 = v15
					return v31
				} else {
					v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
					v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770600, 0, 4)))
					v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18770604, 0, 4)))
					v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
					v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 108, 4)))
					v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 4, 4)))
					v28 = m.T0[v27].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, v18, v20, v22, v23, v24, int32(0))
					mBase = m.M
					v29 = m.ExcPending
					if v29 != 0 {
						return int32(0)
					} else {
						if v28 != 0 {
							v31 = v15
						} else {
							v31 = int32(18770596)
						}
						return v31
					}
				}
			}
		}
	}
}
func F__ZN12Type_handler29type_handler_long_or_longlongEjb(m *base.Module, l0 int32, l1 int32) int32 {
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v6 = base.B2i32(base.Ui32(l0) < base.Ui32(int32(10)))
	if base.Ui32(l0) < base.Ui32(int32(10)) {
		v7 = int32(18769788)
	} else {
		v7 = int32(18769812)
	}
	if base.Ui32(l0) < base.Ui32(int32(10)) {
		v10 = int32(18769716)
	} else {
		v10 = int32(18769752)
	}
	if l1 != 0 {
		v11 = v7
	} else {
		v11 = v10
	}
	return v11
}

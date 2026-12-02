package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZThn176_N18Item_trigger_field9set_valueEP3THDP11sp_rcontextPP4Item(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v18 int32
	_ = v18
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v40 int32
	_ = v40
	var v41 int32
	_ = v41
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	var v61 int64
	_ = v61
	v7 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0-int32(108))), 0, 1))))
	if v7&int32(4) != 0 {
		v25 = l0 - int32(24)
		v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
		v27 = F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m, l1, v26, l3)
		mBase = m.M
		v28 = m.ExcPending
		if v28 != 0 {
			return int32(0)
		} else {
			if v27 == int32(0) {
				return int32(1)
			} else {
				v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 99, 1))))
				if v34&int32(24) != 0 {
					return int32(0)
				} else {
					v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
					v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 504, 1))))
					v41 = int32(1)
					*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 504, 1))) = uint8(v41)
					v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
					v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
					v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4)))
					v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, v27, v43, int32(0))
					mBase = m.M
					v48 = m.ExcPending
					if v48 != 0 {
						return int32(0)
					} else {
						v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
						*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 504, 1))) = uint8(v40)
						v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
						v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 352, 4)))
						v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 100, 2))))
						v60 = v54 + int32(base.Ui32(v55)>>(uint(int32(3))%32))&int32(8184)
						v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v61 | int64(1)<<(uint(base.I64_extend_i32_u(v55))%64)
						return int32(base.Ui32(v47) >> (uint(int32(31)) % 32))
					}
				}
			}
		}
	} else {
		v11 = l0 - int32(176)
		v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4)))
		v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 44, 4)))
		v15 = m.T0[v14].(func(*base.Module, int32, int32, int32) int32)(m, v11, l1, int32(0))
		mBase = m.M
		v18 = m.ExcPending
		if v18 != 0 {
			return int32(0)
		} else {
			if v15 == int32(0) {
				v25 = l0 - int32(24)
				v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
				v27 = F__ZN3THD31sp_fix_func_item_for_assignmentEPK5FieldPP4Item(m, l1, v26, l3)
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					if v27 == int32(0) {
						return int32(1)
					} else {
						v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 99, 1))))
						if v34&int32(24) != 0 {
							return int32(0)
						} else {
							v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v33)), 12, 4)))
							v40 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 504, 1))))
							v41 = int32(1)
							*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v39)), 504, 1))) = uint8(v41)
							v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
							v45 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 4)))
							v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 64, 4)))
							v47 = m.T0[v46].(func(*base.Module, int32, int32, int32) int32)(m, v27, v43, int32(0))
							mBase = m.M
							v48 = m.ExcPending
							if v48 != 0 {
								return int32(0)
							} else {
								v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
								v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v49)), 12, 4)))
								*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50)), 504, 1))) = uint8(v40)
								v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 4)))
								v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 12, 4)))
								v54 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v53)), 352, 4)))
								v55 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 100, 2))))
								v60 = v54 + int32(base.Ui32(v55)>>(uint(int32(3))%32))&int32(8184)
								v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8)))
								*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v60)), 0, 8))) = v61 | int64(1)<<(uint(base.I64_extend_i32_u(v55))%64)
								return int32(base.Ui32(v47) >> (uint(int32(31)) % 32))
							}
						}
					}
				}
			} else {
				return int32(1)
			}
		}
	}
}

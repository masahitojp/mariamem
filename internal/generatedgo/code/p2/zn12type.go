package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN12Type_handler19string_type_handlerEj(m *base.Module, l0 int32) int32 {
	var v14 int32
	_ = v14
	if base.Ui32(int32(16777215)) < base.Ui32(l0) {
		return int32(18770124)
	} else {
		if base.Ui32(int32(65535)) < base.Ui32(l0) {
			return int32(18770112)
		} else {
			if base.Ui32(int32(65531)) < base.Ui32(l0) {
				v14 = int32(18770136)
			} else {
				v14 = int32(18770064)
			}
			return v14
		}
	}
}
func F__ZN12Type_handler32aggregate_for_result_traditionalEPKS_S1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v19 int32
	_ = v19
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v55 int32
	_ = v55
	var v61 int32
	_ = v61
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	if l0 == l1 {
		v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
		v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v6)), 28, 4)))
		v8 = m.T0[v7].(func(*base.Module, int32) int32)(m, l0)
		mBase = m.M
		v11 = m.ExcPending
		if v11 != 0 {
			return int32(0)
		} else {
			switch v8 {
			case 0:
				v65 = int32(18769884)
				return v65
			case 1, 2, 3, 4, 5, 6, 7, 8, 9:
				return l0
			case 10:
				return int32(18769992)
			default:
				if v8 != int32(253) {
					v65 = l0
					return v65
				} else {
					return int32(18770064)
				}
			}
		}
	} else {
		v19 = int32(18770076)
		if base.B2i32(l0 == v19)&base.B2i32(l1 == int32(18769668)) != 0 {
			v65 = v19
			return v65
		} else {
			if base.B2i32(l0 == int32(18769668))&base.B2i32(l1 == int32(18770076)) != 0 {
				v65 = v19
				return v65
			} else {
				v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
				v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 36, 4)))
				v32 = m.T0[v31].(func(*base.Module, int32) int32)(m, l0)
				mBase = m.M
				v33 = m.ExcPending
				if v33 != 0 {
					return int32(0)
				} else {
					if v32 < int32(17) {
						v38 = v32
					} else {
						v38 = v32 - int32(229)
					}
					v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v41)), 36, 4)))
					v43 = m.T0[v42].(func(*base.Module, int32) int32)(m, l1)
					mBase = m.M
					v44 = m.ExcPending
					if v44 != 0 {
						return int32(0)
					} else {
						if v43 < int32(17) {
							v49 = v43
						} else {
							v49 = v43 - int32(229)
						}
						v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v38*int32(104)+v49<<(uint(int32(2))%32)+int32(16037296))), 0, 4)))
						if base.Ui32(v55) <= base.Ui32(int32(255)) {
							v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55<<(uint(int32(2))%32))), 16993864, 4)))
							v62 = v61
						} else {
							v62 = int32(0)
						}
						v65 = v62
						return v65
					}
				}
			}
		}
	}
}

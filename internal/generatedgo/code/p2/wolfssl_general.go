package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_GENERAL_NAME_set0_value(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	if l1 != int32(2) {
		return
	} else {
		if l0 == int32(0) {
			return
		} else {
			if l2 == int32(0) {
				return
			} else {
				F_wolfSSL_GENERAL_NAME_type_free(m, l0)
				mBase = m.M
				v11 = m.ExcPending
				if v11 != 0 {
					return
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(2)
					return
				}
			}
		}
	}
}
func F_wolfSSL_GENERAL_NAME_set_type(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	if l0 == int32(0) {
		return int32(-173)
	} else {
		F_wolfSSL_GENERAL_NAME_type_free(m, l0)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
			switch l1 {
			case 0:
				v27 = F_wolfSSL_Malloc(m, int32(8))
				mBase = m.M
				v28 = m.ExcPending
				if v28 != 0 {
					return int32(0)
				} else {
					*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v27
					if v27 == int32(0) {
						return int32(-125)
					} else {
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27)), 0, 8))) = int64(0)
						return int32(1)
					}
				}
			default:
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(9)
				v41 = F_wolfSSL_Malloc(m, int32(88))
				mBase = m.M
				v42 = m.ExcPending
				if v42 != 0 {
					return int32(0)
				} else {
					if v41 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
						return int32(-125)
					} else {
						base.MemoryFill(m, v41, int32(0), int32(88))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v41
						return int32(1)
					}
				}
			case 6:
				v13 = F_wolfSSL_Malloc(m, int32(88))
				mBase = m.M
				v14 = m.ExcPending
				if v14 != 0 {
					return int32(0)
				} else {
					if v13 == int32(0) {
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
						return int32(-125)
					} else {
						base.MemoryFill(m, v13, int32(0), int32(88))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v13
						return int32(1)
					}
				}
			}
		}
	}
}

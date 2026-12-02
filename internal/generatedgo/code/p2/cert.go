package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_DoCertFatalAlert(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v22 int32
	_ = v22
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v39 int32
	_ = v39
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v49 int32
	_ = v49
	var v57 int32
	_ = v57
	var v58 int32
	_ = v58
	var v60 int32
	_ = v60
	if l0 == int32(0) {
		return
	} else {
		if l1 == int32(0) {
			return
		} else {
			F_WOLFSSL_ERROR_LINE(m, l1, int32(8442516), int32(14564), int32(8706728), int32(0))
			mBase = m.M
			v14 = m.ExcPending
			if v14 != 0 {
				return
			} else {
				if base.Ui32(l1+int32(151)) < base.Ui32(int32(2)) {
					v38 = int32(45)
				} else {
					switch l1 + int32(361) {
					case 0:
						v38 = int32(44)
					case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
						v38 = int32(42)
					case 16:
						v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 806, 1))))
						if v34&int32(32) != 0 {
							v37 = int32(116)
						} else {
							v37 = int32(40)
						}
						v38 = v37
					default:
						v22 = int32(48)
						if base.Ui32(l1+int32(238)) < base.Ui32(int32(2)) {
							v38 = v22
						} else {
							if l1 == int32(-188) {
								v38 = v22
							} else {
								v38 = int32(42)
							}
						}
					}
				}
				v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
				if v39 == int32(0) {
					v57 = F_SendAlert_ex(m, l0, int32(2), v38)
					mBase = m.M
					v58 = m.ExcPending
					if v58 != 0 {
						return
					} else {
						v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
						*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v60 | int32(16777216)
						return
					}
				} else {
					v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 8))) = int64(0)
					v45 = F_SendAlert_ex(m, l0, v39, v42)
					mBase = m.M
					v46 = m.ExcPending
					if v46 != 0 {
						return
					} else {
						if v45 == int32(0) {
							v57 = F_SendAlert_ex(m, l0, int32(2), v38)
							mBase = m.M
							v58 = m.ExcPending
							if v58 != 0 {
								return
							} else {
								v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v60 | int32(16777216)
								return
							}
						} else {
							v49 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4)))
							if v49 == int32(2) {
							} else {
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 444, 4))) = int32(2)
								*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 440, 4))) = v38
							}
							v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4)))
							*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 804, 4))) = v60 | int32(16777216)
							return
						}
					}
				}
			}
		}
	}
}

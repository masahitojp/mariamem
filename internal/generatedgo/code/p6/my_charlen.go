package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_charlen_cp932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v50 int32
	_ = v50
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v8 = int32(1)
		v9 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if int32(0) <= v9 {
			v50 = v8
			return v50
		} else {
			if base.Ui32((v9+int32(95))&int32(255)) < base.Ui32(int32(63)) {
				v50 = v8
				return v50
			} else {
				if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
					return int32(-102)
				} else {
					if base.B2i32(v9 != int32(-128))&base.B2i32(base.Ui32(v9) < base.Ui32(int32(-96))) == int32(0) {
						if base.Ui32(int32(28)) < base.Ui32((v9+int32(32))&int32(255)) {
							v50 = int32(0)
						} else {
							v36 = int32(2)
							v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							if v37 < int32(-3) {
								v50 = v36
							} else {
								if base.Ui32((v37+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
									v50 = v36
								} else {
									v50 = int32(0)
								}
							}
						}
					} else {
						v36 = int32(2)
						v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						if v37 < int32(-3) {
							v50 = v36
						} else {
							if base.Ui32((v37+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
								v50 = v36
							} else {
								v50 = int32(0)
							}
						}
					}
					return v50
				}
			}
		}
	}
}

package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_charlen_ujis(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v14 int32
	_ = v14
	var v20 int32
	_ = v20
	var v35 int32
	_ = v35
	var v49 int32
	_ = v49
	var v56 int32
	_ = v56
	var v69 int32
	_ = v69
	var v76 int32
	_ = v76
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v8 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if int32(0) <= v8 {
			return int32(1)
		} else {
			v14 = l1 + int32(2)
			if base.Ui32(l2) < base.Ui32(v14) {
				return int32(-102)
			} else {
				if v8 == int32(-114) {
					v20 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
					if base.Ui32(int32(63)) <= base.Ui32((v20+int32(95))&int32(255)) {
						return int32(0)
					} else {
						return int32(2)
					}
				} else {
					if base.Ui32((v8+int32(1))&int32(255)) < base.Ui32(int32(162)) {
						if base.Ui32(l1+int32(3)) <= base.Ui32(l2) {
							if v8 != int32(-113) {
								return int32(0)
							} else {
								v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
								if base.Ui32((v49+int32(1))&int32(255)) < base.Ui32(int32(162)) {
									return int32(0)
								} else {
									v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
									if base.Ui32((v56+int32(1))&int32(255)) <= base.Ui32(int32(161)) {
										return int32(0)
									} else {
										return int32(3)
									}
								}
							}
						} else {
							if v8 != int32(-113) {
								return int32(0)
							} else {
								v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
								if base.Ui32(int32(162)) <= base.Ui32((v69+int32(1))&int32(255)) {
									v76 = int32(-103)
								} else {
									v76 = int32(0)
								}
								return v76
							}
						}
					} else {
						v35 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						if base.Ui32((v35+int32(1))&int32(255)) <= base.Ui32(int32(161)) {
							if base.Ui32(l1+int32(3)) <= base.Ui32(l2) {
								if v8 != int32(-113) {
									return int32(0)
								} else {
									v49 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
									if base.Ui32((v49+int32(1))&int32(255)) < base.Ui32(int32(162)) {
										return int32(0)
									} else {
										v56 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 0, 1))))
										if base.Ui32((v56+int32(1))&int32(255)) <= base.Ui32(int32(161)) {
											return int32(0)
										} else {
											return int32(3)
										}
									}
								}
							} else {
								if v8 != int32(-113) {
									return int32(0)
								} else {
									v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
									if base.Ui32(int32(162)) <= base.Ui32((v69+int32(1))&int32(255)) {
										v76 = int32(-103)
									} else {
										v76 = int32(0)
									}
									return v76
								}
							}
						} else {
							return int32(2)
						}
					}
				}
			}
		}
	}
}

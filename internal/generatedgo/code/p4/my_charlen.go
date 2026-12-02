package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_charlen_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v43 int32
	_ = v43
	var v48 int32
	_ = v48
	var v51 int32
	_ = v51
	var v60 int32
	_ = v60
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v74 int32
	_ = v74
	var v81 int32
	_ = v81
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	v4 = int32(0)
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if base.Ui32(v8) <= base.Ui32(int32(239)) {
			if int32(0) <= base.I32_extend8_s(v8) {
				return int32(1)
			} else {
				if base.Ui32(v8) < base.Ui32(int32(194)) {
					v86 = v4
					return v86
				} else {
					if base.Ui32(v8) <= base.Ui32(int32(223)) {
						if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
							return int32(-102)
						} else {
							v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							if v27 < int32(-64) {
								v30 = int32(2)
							} else {
								v30 = int32(0)
							}
							return v30
						}
					} else {
						if base.Ui32(l2) < base.Ui32(l1+int32(3)) {
							return int32(-103)
						} else {
							v37 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
							if int32(-65) < v37 {
								v86 = v4
								return v86
							} else {
								v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
								if int32(-65) < v40 {
									v86 = v4
									return v86
								} else {
									v43 = int32(3)
									if base.Ui32(int32(-97)) < base.Ui32(v37) {
										v48 = v43
									} else {
										v48 = int32(0)
									}
									if v8 != int32(224) {
										v51 = v43
									} else {
										v51 = v48
									}
									return v51
								}
							}
						}
					}
				}
			}
		} else {
			if base.Ui32(int32(244)) < base.Ui32(v8) {
				v86 = v4
				return v86
			} else {
				if base.Ui32(l2) < base.Ui32(l1+int32(4)) {
					return int32(-104)
				} else {
					v60 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
					if int32(-65) < v60 {
						v86 = v4
					} else {
						v63 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
						if int32(-65) < v63 {
							v86 = v4
						} else {
							v66 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 3, 1))))
							if int32(-65) < v66 {
								v86 = v4
							} else {
								if base.B2i32(v8 == int32(240))&base.B2i32(base.Ui32(v60) < base.Ui32(int32(-112))) != 0 {
									v86 = v4
								} else {
									v74 = int32(4)
									if base.Ui32(v60&int32(255)) < base.Ui32(int32(144)) {
										v81 = v74
									} else {
										v81 = int32(0)
									}
									if v8 != int32(244) {
										v84 = v74
									} else {
										v84 = v81
									}
									v86 = v84
								}
							}
						}
					}
					return v86
				}
			}
		}
	}
}

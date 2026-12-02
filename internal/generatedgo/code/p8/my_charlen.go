package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_charlen_euckr(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v43 int32
	_ = v43
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if int32(0) <= v7 {
			return int32(1)
		} else {
			if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
				return int32(-102)
			} else {
				v18 = v7 & int32(255)
				if v18 == int32(128) {
					v43 = int32(0)
				} else {
					if v18 == int32(255) {
						v43 = int32(0)
					} else {
						v23 = int32(2)
						v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
						if base.Ui32(int32(129)) < base.Ui32((v24+int32(1))&int32(255)) {
							v43 = v23
						} else {
							if base.Ui32(int32(229)) < base.Ui32((v24&int32(-33)-int32(91))&int32(255)) {
								v43 = v23
							} else {
								v43 = int32(0)
							}
						}
					}
				}
				return v43
			}
		}
	}
}
func F_my_charlen_gb2312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v23 int32
	_ = v23
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v7 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if int32(0) <= v7 {
			return int32(1)
		} else {
			if base.Ui32(l2) < base.Ui32(l1+int32(2)) {
				return int32(-102)
			} else {
				if base.Ui32(int32(86)) < base.Ui32((v7+int32(95))&int32(255)) {
					return int32(0)
				} else {
					v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
					if base.Ui32((v23+int32(1))&int32(255)) <= base.Ui32(int32(161)) {
						return int32(0)
					} else {
						return int32(2)
					}
				}
			}
		}
	}
}
func F_my_charlen_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var v53 int32
	_ = v53
	v4 = int32(0)
	if base.Ui32(l2) <= base.Ui32(l1) {
		return int32(-101)
	} else {
		v8 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
		if base.Ui32(int32(239)) < base.Ui32(v8) {
			v53 = v4
			return v53
		} else {
			if int32(0) <= base.I32_extend8_s(v8) {
				return int32(1)
			} else {
				if base.Ui32(v8) < base.Ui32(int32(194)) {
					v53 = v4
					return v53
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
								v53 = v4
							} else {
								v40 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 2, 1))))
								if int32(-65) < v40 {
									v53 = v4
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
									v53 = v51
								}
							}
							return v53
						}
					}
				}
			}
		}
	}
}

package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_tailoring_8bit(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v9 int64
	_ = v9
	var v11 int64
	_ = v11
	var v18 int64
	_ = v18
	var v23 int64
	_ = v23
	var v28 int64
	_ = v28
	var v32 int64
	_ = v32
	var v35 int64
	_ = v35
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v49 int64
	_ = v49
	var v53 int64
	_ = v53
	var v58 int64
	_ = v58
	var v61 int64
	_ = v61
	var v65 int64
	_ = v65
	var v70 int64
	_ = v70
	var v72 int64
	_ = v72
	var v74 int64
	_ = v74
	var v76 int64
	_ = v76
	var v82 int64
	_ = v82
	var v85 int64
	_ = v85
	var v89 int64
	_ = v89
	var v90 int64
	_ = v90
	var v91 int64
	_ = v91
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
	if v5&int32(1048576) != 0 {
		v9 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15914408, 0, 8)))
		switch l2 {
		case 0:
			v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913576, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v11
		case 1:
			v91 = v9
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v91
		default:
			if l2&int32(-194) == int32(0) {
				v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15914416, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v18
			} else {
				if base.Ui32(l2) < base.Ui32(int32(8)) {
					v23 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15914424, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v23
				} else {
					if base.Ui32(l2) < base.Ui32(int32(16)) {
						v28 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15914432, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v28
					} else {
						v32 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15914440, 0, 8)))
						if l2&int32(-224) != 0 {
							v35 = int64(0)
						} else {
							v35 = v32
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v35
					}
				}
			}
		}
	} else {
		if v5&int32(2097152) != 0 {
			v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913584, 0, 8)))
			switch l2 {
			case 0:
				v42 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913576, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v42
			case 1:
				v91 = v40
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v91
			default:
				if l2&int32(-194) == int32(0) {
					v49 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913592, 0, 8)))
					if v5&int32(16777216) != 0 {
						v53 = v49
					} else {
						v53 = int64(0)
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v53
				} else {
					if base.Ui32(l2) < base.Ui32(int32(8)) {
						v58 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913624, 0, 8)))
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v58
					} else {
						v61 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913656, 0, 8)))
						if base.Ui32(l2) <= base.Ui32(int32(15)) {
							v65 = v61
						} else {
							v65 = int64(0)
						}
						*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v65
					}
				}
			}
		} else {
			if v5&int32(25165824) != 0 {
				v70 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913584, 0, 8)))
				switch l2 {
				case 0:
					v72 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913576, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v72
				case 1:
					v91 = v70
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v91
				default:
					v74 = int64(0)
					v76 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913592, 0, 8)))
					if int32(base.Ui32(v5&int32(16777216))>>(uint(int32(24))%32)) != 0 {
						v82 = v76
					} else {
						v82 = v74
					}
					if l2&int32(-194) != 0 {
						v85 = v74
					} else {
						v85 = v82
					}
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v85
				}
			} else {
				v89 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15913576, 0, 8)))
				if l2 != 0 {
					v90 = int64(0)
				} else {
					v90 = v89
				}
				v91 = v90
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v91
			}
		}
	}
	return
}

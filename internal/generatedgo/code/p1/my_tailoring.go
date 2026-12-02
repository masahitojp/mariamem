package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_tailoring_ascii_caseup_ci_generic(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v8 int64
	_ = v8
	var v15 int64
	_ = v15
	var v20 int64
	_ = v20
	var v25 int64
	_ = v25
	var v29 int64
	_ = v29
	var v32 int64
	_ = v32
	var v33 int64
	_ = v33
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15912280, 0, 8)))
	switch l2 {
	case 0:
		v8 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911448, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v8
		return
	case 1:
		v33 = v6
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
		return
	default:
		if l2&int32(-194) == int32(0) {
			v15 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15912288, 0, 8)))
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v15
			return
		} else {
			if base.Ui32(l2) < base.Ui32(int32(8)) {
				v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15912296, 0, 8)))
				*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v20
				return
			} else {
				if base.Ui32(l2) < base.Ui32(int32(16)) {
					v25 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15912304, 0, 8)))
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v25
					return
				} else {
					v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15912312, 0, 8)))
					if l2&int32(-224) != 0 {
						v32 = int64(0)
					} else {
						v32 = v29
					}
					v33 = v32
					*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v33
					return
				}
			}
		}
	}
}
func F_my_tailoring_by_digit_flags(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v6 int64
	_ = v6
	var v10 int64
	_ = v10
	var v12 int64
	_ = v12
	var v14 int64
	_ = v14
	var v16 int64
	_ = v16
	var v22 int64
	_ = v22
	var v25 int64
	_ = v25
	var v26 int64
	_ = v26
	v6 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911456, 0, 8)))
	if l2&int32(25165824) != 0 {
		v10 = v6
	} else {
		v10 = int64(0)
	}
	switch l1 {
	case 0:
		v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911448, 0, 8)))
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v12
		return
	case 1:
		v26 = v10
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v26
		return
	default:
		v14 = int64(0)
		v16 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 15911464, 0, 8)))
		if int32(base.Ui32(l2&int32(16777216))>>(uint(int32(24))%32)) != 0 {
			v22 = v16
		} else {
			v22 = v14
		}
		if l1&int32(-194) != 0 {
			v25 = v14
		} else {
			v25 = v22
		}
		v26 = v25
		*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 8))) = v26
		return
	}
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_init_tree(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v73 int32
	_ = v73
	var v74 int32
	_ = v74
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = int32(18541976)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 328, 4))) = l5
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 272, 4))) = l2
	v14 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 276, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 336, 4))) = v14
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 332, 4))) = l7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 284, 4))) = l6
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 264, 4))) = v14
	if v14 < l3 {
		v25 = l3
	} else {
		v25 = v14
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v25
	v27 = int32(8192)
	if base.Ui32(l1) <= base.Ui32(v27) {
		v30 = v27
	} else {
		v30 = l1
	}
	v34 = (v30 + int32(8191)) & int32(-8192)
	if l3 < int32(0) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v25 + int32(4)
		v58 = v34
	} else {
		if l5 != 0 {
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v25 + int32(4)
			v58 = v34
		} else {
			if base.B2i32(l3&int32(3) == int32(0))&base.B2i32(base.Ui32(int32(5)) <= base.Ui32(l3)) != 0 {
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = int32(0)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4))) = v25 + int32(4)
				v58 = v34
			} else {
				v44 = int32(12)
				*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4))) = v44
				v48 = l3 + v44
				v49 = base.I32_div_u_s(v34, v48)
				if base.Ui32(v34) < base.Ui32(v48) {
					v51 = int32(1)
				} else {
					v51 = v49
				}
				v58 = v51 * v48
			}
		}
	}
	v63 = int32(base.Ui32(l7)>>(uint(int32(18))%32)) & int32(1)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 324, 1))) = uint8(v63)
	if v63 == int32(0) {
		v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18895576, 0, 4)))
		F_init_alloc_root(m, v68, l0+int32(288), v58, int32(0), l7)
		mBase = m.M
		v73 = m.ExcPending
		if v73 != 0 {
			return
		} else {
			v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 268, 4)))
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 300, 4))) = v74 + int32(12)
			return
		}
	} else {
		return
	}
}

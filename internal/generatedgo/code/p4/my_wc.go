package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_wc_mb_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v45 int32
	_ = v45
	if base.Ui32(l3) <= base.Ui32(l2) {
		v45 = int32(-101)
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v45
L2:
	;
	v9 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 64, 4)))
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 4, 4)))
	if v11 == v9 {
		v45 = v9
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v14 = v11
	v17 = v10
	goto L4
L4:
	;
	v20 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 2))))
	if base.Ui32(l1) < base.Ui32(v20) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v45 = v9
	goto L1
L6:
	;
	v40 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(12))), 0, 4)))
	if v40 != 0 {
		v14 = v40
		v17 = v17 + int32(8)
		goto L4
	} else {
		goto L9
	}
L7:
	;
	v24 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17+int32(2))), 0, 2))))
	if base.Ui32(v24) < base.Ui32(l1) {
		goto L6
	} else {
		goto L8
	}
L8:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+(l1-v20))), 0, 1))))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v28)
	v30 = int32(0)
	return base.B2i32(l1 == v30) | base.B2i32(v28 != v30)
L9:
	;
	goto L5
}
func F_my_wc_to_printable_filename(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v8 = F_my_wc_to_printable_ex(m, l0, l1, l2, l3, int32(92), int32(5), int32(1))
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}

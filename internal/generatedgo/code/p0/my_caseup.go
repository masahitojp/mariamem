package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_caseup_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v34 int32
	_ = v34
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v46 int32
	_ = v46
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	if base.Ui32(l2) < base.Ui32(int32(2)) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return l2
L2:
	;
	v13 = l1 + l2
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v18 = l1
	v20 = l3
	goto L3
L3:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18+int32(1))), 0, 1))))
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(4))), 0, 4)))
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 1))))
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29+v30<<(uint(int32(2))%32))), 0, 4)))
	if v34 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L4:
	;
	goto L1
L5:
	;
	v46 = v20 + int32(2)
	if base.Ui32(l3+l4) < base.Ui32(v46) {
		goto L1
	} else {
		goto L9
	}
L6:
	;
	v44 = v30<<(uint(int32(8))%32) | v28
	goto L5
L7:
	;
	goto L8
L8:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v34+v28<<(uint(int32(3))%32))), 0, 4)))
	v44 = v43
	goto L5
L9:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v44) {
		goto L1
	} else {
		goto L10
	}
L10:
	;
	v50 = int32(8)
	v56 = v44<<(uint(v50)%32) | int32(base.Ui32(v44&int32(65280))>>(uint(v50)%32))
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 2))) = uint16(v56)
	v59 = v18 + int32(2)
	if base.Ui32(v13) <= base.Ui32(v59) {
		goto L1
	} else {
		goto L11
	}
L11:
	;
	if base.Ui32(v18+int32(4)) <= base.Ui32(v13) {
		v18 = v59
		v20 = v46
		goto L3
	} else {
		goto L12
	}
L12:
	;
	goto L4
}
func F_my_caseup_ujis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 48, 4)))
	v8 = F_my_casefold_ujis(m, l0, l1, l2, l3, v6, int32(1))
	mBase = m.M
	v11 = m.ExcPending
	if v11 != 0 {
		return int32(0)
	} else {
		return v8
	}
}

package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z23dict_foreign_find_indexPK12dict_table_tPPKcS4_mPK12dict_index_tbmP7fkerr_tPmPPS5_(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v31 int32
	_ = v31
	var v39 int32
	_ = v39
	var v60 int32
	_ = v60
	if l6 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(1)
	goto L3
L2:
	;
	goto L3
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	if v13 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v60
L5:
	;
	v23 = v13
	goto L8
L6:
	;
	goto L7
L7:
	;
	v60 = int32(0)
	goto L4
L8:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 37, 1))))
	if v24&int32(14) != 0 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L7
L10:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 60, 4)))
	if v39 != 0 {
		v23 = v39
		goto L8
	} else {
		goto L16
	}
L11:
	;
	v28 = F__Z26dict_foreign_qualify_indexPK12dict_table_tPPKcS4_mPK12dict_index_tS7_bmP7fkerr_tPmPPS5_(m, l0, l1, l2, l3, v23, l4, int32(1), l5, l6, l7, l8)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	return int32(0)
L13:
	;
	if v28 == int32(0) {
		goto L10
	} else {
		goto L14
	}
L14:
	;
	if l6 == int32(0) {
		v60 = v23
		goto L4
	} else {
		goto L15
	}
L15:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l6)), 0, 4))) = int32(0)
	return v23
L16:
	;
	goto L9
}

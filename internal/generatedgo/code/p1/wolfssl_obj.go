package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_nid2sn(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v25 int32
	_ = v25
	var v29 int32
	_ = v29
	var v33 int32
	_ = v33
	var v39 int32
	_ = v39
	var v43 int32
	_ = v43
	var v47 int32
	_ = v47
	if l0 == int32(40) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(8813334)
L2:
	;
	goto L3
L3:
	;
	v10 = int32(-2160)
	goto L6
L4:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531592))), 12, 4)))
	return v47
L5:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531572))), 12, 4)))
	return v43
L6:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531552))), 0, 4)))
	if l0 == v13 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531612))), 12, 4)))
	return v39
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531552))), 12, 4)))
	return v17
L9:
	;
	goto L10
L10:
	;
	if v10 == int32(0) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	return int32(0)
L12:
	;
	goto L13
L13:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531572))), 0, 4)))
	if v25 == l0 {
		goto L5
	} else {
		goto L14
	}
L14:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531592))), 0, 4)))
	if v29 == l0 {
		goto L4
	} else {
		goto L15
	}
L15:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10+int32(18531612))), 0, 4)))
	if l0 != v33 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	v10 = v10 + int32(80)
	goto L6
L17:
	;
	goto L18
L18:
	;
	goto L7
}

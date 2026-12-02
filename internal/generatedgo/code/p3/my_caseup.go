package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_caseup_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v41 int32
	_ = v41
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v56 int32
	_ = v56
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v69 int32
	_ = v69
	var v72 int32
	_ = v72
	v14 = m.G0
	v16 = v14 - int32(16)
	m.G0 = v16
	if l2 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	m.G0 = v16 + int32(16)
	return l2
L2:
	;
	v21 = l1 + l2
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 68, 4)))
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 24, 4)))
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v27 = l1
	v29 = l3
	goto L3
L3:
	;
	v41 = m.T0[v25].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v16+int32(12), v27, v21)
	mBase = m.M
	v44 = m.ExcPending
	if v44 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	goto L1
L5:
	;
	return int32(0)
L6:
	;
	if v41 <= int32(0) {
		goto L1
	} else {
		goto L7
	}
L7:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4)))
	v48 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	if base.Ui32(v48) < base.Ui32(v47) {
		v66 = v47
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v68 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v66, v29, l3+l4)
	mBase = m.M
	v69 = m.ExcPending
	if v69 != 0 {
		goto L5
	} else {
		goto L11
	}
L9:
	;
	v50 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 4, 4)))
	v56 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v50+int32(base.Ui32(v47)>>(uint(int32(6))%32))&int32(67108860))), 0, 4)))
	if v56 == int32(0) {
		v66 = v47
		goto L8
	} else {
		goto L10
	}
L10:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v56+v47&int32(255)<<(uint(int32(3))%32))), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 12, 4))) = v64
	v66 = v64
	goto L8
L11:
	;
	if v68 != v41 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v72 = v27 + v41
	if base.Ui32(v72) < base.Ui32(v21) {
		v27 = v72
		v29 = v29 + v41
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L4
}

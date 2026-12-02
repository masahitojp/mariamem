package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_well_formed_char_length_8bit(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	v8 = l2 - l1
	if base.Ui32(v8) < base.Ui32(l3) {
		v10 = v8
	} else {
		v10 = l3
	}
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1 + v10
	return v10
}
func F_my_well_formed_char_length_utf16(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v36 int32
	_ = v36
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v54 int32
	_ = v54
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	if l3 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v54
L2:
	;
	v14 = l1
	v18 = int32(0)
	goto L5
L3:
	;
	v41 = l1
	goto L4
L4:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v41
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	v54 = l3
	goto L1
L5:
	;
	v23 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 104, 4)))
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 20, 4)))
	v25 = m.T0[v24].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, v11+int32(12), v14, l2)
	mBase = m.M
	v28 = m.ExcPending
	if v28 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v41 = v36
	goto L4
L7:
	;
	return int32(0)
L8:
	;
	if v25 <= int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v14
	if base.Ui32(v14) < base.Ui32(l2) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v36 = v14 + v25
	v38 = v18 + int32(1)
	if l3 != v38 {
		v14 = v36
		v18 = v38
		goto L5
	} else {
		goto L15
	}
L12:
	;
	v34 = v14
	goto L14
L13:
	;
	v34 = int32(0)
	goto L14
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v34
	v54 = v18
	goto L1
L15:
	;
	goto L6
}
func F_my_well_formed_char_length_utf8mb3(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = l1
	v17 = int32(0)
	goto L4
L2:
	;
	v69 = l1
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v69
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	return l3
L4:
	;
	if base.Ui32(v12) < base.Ui32(l2) {
		goto L7
	} else {
		goto L8
	}
L5:
	;
	v69 = v64
	goto L3
L6:
	;
	v64 = v12 + v62
	v66 = v17 + int32(1)
	if l3 != v66 {
		v12 = v64
		v17 = v66
		goto L4
	} else {
		goto L26
	}
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if base.Ui32(int32(239)) < base.Ui32(v21) {
		goto L10
	} else {
		goto L11
	}
L8:
	;
	v55 = int32(0)
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v55
	return v17
L10:
	;
	v55 = v12
	goto L9
L11:
	;
	if int32(0) <= base.I32_extend8_s(v21) {
		goto L12
	} else {
		goto L13
	}
L12:
	;
	v62 = int32(1)
	goto L6
L13:
	;
	goto L14
L14:
	;
	if base.Ui32(v21) < base.Ui32(int32(194)) {
		goto L10
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(v21) <= base.Ui32(int32(223)) {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	if base.Ui32(l2) < base.Ui32(v12+int32(2)) {
		goto L10
	} else {
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	if base.Ui32(l2) < base.Ui32(v12+int32(3)) {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-64) <= v35 {
		goto L10
	} else {
		goto L20
	}
L20:
	;
	v62 = int32(2)
	goto L6
L21:
	;
	v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-65) < v42 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))))
	if int32(-65) < v45 {
		goto L10
	} else {
		goto L23
	}
L23:
	;
	v48 = int32(3)
	if v21 != int32(224) {
		v62 = v48
		goto L6
	} else {
		goto L24
	}
L24:
	;
	if base.Ui32(int32(-97)) < base.Ui32(v42) {
		v62 = v48
		goto L6
	} else {
		goto L25
	}
L25:
	;
	goto L10
L26:
	;
	goto L5
}

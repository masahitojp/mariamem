package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_well_formed_char_length_big5(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v34 int32
	_ = v34
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v59 int32
	_ = v59
	var v64 int32
	_ = v64
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v64
	return l3 - v59
L2:
	;
	v59 = l3
	v64 = l1
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = l1
	v18 = l3
	goto L5
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if int32(0) <= v20 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v59 = v55
	v64 = v53
	goto L1
L7:
	;
	v55 = v18 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v53) {
		v59 = v55
		v64 = v53
		goto L1
	} else {
		goto L16
	}
L8:
	;
	v53 = v13 + int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v26 = v13 + int32(2)
	if base.Ui32(l2) < base.Ui32(v26) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v13
	return l3 - v18
L12:
	;
	if base.Ui32(int32(88)) < base.Ui32((v20+int32(95))&int32(255)) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32(int32(192)) < base.Ui32((v34-int32(127))&int32(255)) {
		v53 = v26
		goto L7
	} else {
		goto L14
	}
L14:
	;
	if base.Ui32(int32(161)) < base.Ui32((v34+int32(1))&int32(255)) {
		v53 = v26
		goto L7
	} else {
		goto L15
	}
L15:
	;
	goto L11
L16:
	;
	if v18 != int32(1) {
		v13 = v53
		v18 = v55
		goto L5
	} else {
		goto L17
	}
L17:
	;
	goto L6
}
func F_my_well_formed_char_length_ujis(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v43 int32
	_ = v43
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v62 int32
	_ = v62
	var v76 int32
	_ = v76
	var v80 int32
	_ = v80
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v84
	return l3 - v89
L2:
	;
	v84 = l1
	v89 = l3
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = l1
	v18 = l3
	goto L5
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if int32(0) <= v20 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v84 = v76
	v89 = v80
	goto L1
L7:
	;
	v80 = v18 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v76) {
		v84 = v76
		v89 = v80
		goto L1
	} else {
		goto L24
	}
L8:
	;
	v76 = v13 + int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v26 = v13 + int32(2)
	if base.Ui32(l2) < base.Ui32(v26) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v13
	return l3 - v18
L12:
	;
	v51 = v13 + int32(3)
	if base.Ui32(l2) < base.Ui32(v51) {
		goto L11
	} else {
		goto L20
	}
L13:
	;
	if v20 == int32(-114) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	v30 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32((v30+int32(95))&int32(255)) < base.Ui32(int32(63)) {
		v76 = v26
		goto L7
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if base.Ui32((v20+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L12
	} else {
		goto L18
	}
L17:
	;
	goto L11
L18:
	;
	v43 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32((v43+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L19
	}
L19:
	;
	v76 = v26
	goto L7
L20:
	;
	if v20 != int32(-113) {
		goto L11
	} else {
		goto L21
	}
L21:
	;
	v55 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32((v55+int32(1))&int32(255)) < base.Ui32(int32(162)) {
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v62 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 1))))
	if base.Ui32(int32(161)) < base.Ui32((v62+int32(1))&int32(255)) {
		v76 = v51
		goto L7
	} else {
		goto L23
	}
L23:
	;
	goto L11
L24:
	;
	if v18 != int32(1) {
		v13 = v76
		v18 = v80
		goto L5
	} else {
		goto L25
	}
L25:
	;
	goto L6
}

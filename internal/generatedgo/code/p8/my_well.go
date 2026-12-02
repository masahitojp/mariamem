package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_well_formed_char_length_cp932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v39 int32
	_ = v39
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v70 int32
	_ = v70
	var v75 int32
	_ = v75
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v75
	return l3 - v70
L2:
	;
	v70 = l3
	v75 = l1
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
	if v20 < int32(0) {
		goto L9
	} else {
		goto L10
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v13
	return l3 - v18
L7:
	;
	goto L6
L8:
	;
	v62 = v18 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v59) {
		v70 = v62
		v75 = v59
		goto L1
	} else {
		goto L21
	}
L9:
	;
	v24 = v13 + int32(2)
	if base.Ui32(l2) < base.Ui32(v24) {
		goto L12
	} else {
		goto L13
	}
L10:
	;
	goto L11
L11:
	;
	v59 = v13 + int32(1)
	goto L8
L12:
	;
	if base.Ui32(int32(62)) < base.Ui32((v20+int32(95))&int32(255)) {
		goto L7
	} else {
		goto L20
	}
L13:
	;
	if base.B2i32(v20 != int32(-128))&base.B2i32(base.Ui32(v20) < base.Ui32(int32(-96))) == int32(0) {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	if base.Ui32(int32(28)) < base.Ui32((v20+int32(32))&int32(255)) {
		goto L12
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	v39 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if v39 < int32(-3) {
		v59 = v24
		goto L8
	} else {
		goto L18
	}
L17:
	;
	goto L16
L18:
	;
	if base.Ui32((v39+int32(-64))&int32(255)) < base.Ui32(int32(63)) {
		v59 = v24
		goto L8
	} else {
		goto L19
	}
L19:
	;
	goto L12
L20:
	;
	goto L11
L21:
	;
	if v18 != int32(1) {
		v13 = v59
		v18 = v62
		goto L5
	} else {
		goto L22
	}
L22:
	;
	v70 = v62
	v75 = v59
	goto L1
}
func F_my_well_formed_char_length_euckr(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v66 int32
	_ = v66
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v66
	return l3 - v61
L2:
	;
	v61 = l3
	v66 = l1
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
	v61 = v57
	v66 = v55
	goto L1
L7:
	;
	v57 = v18 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v55) {
		v61 = v57
		v66 = v55
		goto L1
	} else {
		goto L17
	}
L8:
	;
	v55 = v13 + int32(1)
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
	v29 = v20 & int32(255)
	if v29 == int32(128) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v29 == int32(255) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if base.Ui32(int32(129)) < base.Ui32((v34+int32(1))&int32(255)) {
		v55 = v26
		goto L7
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(int32(229)) < base.Ui32((v34&int32(-33)-int32(91))&int32(255)) {
		v55 = v26
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	if v18 != int32(1) {
		v13 = v55
		v18 = v57
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L6
}
func F_my_well_formed_char_length_utf8mb4(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v12 int32
	_ = v12
	var v19 int32
	_ = v19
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
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	var v64 int32
	_ = v64
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v86 int32
	_ = v86
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	if l3 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v12 = l1
	v19 = int32(0)
	goto L4
L2:
	;
	v93 = l1
	goto L3
L3:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v93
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
	v93 = v88
	goto L3
L6:
	;
	v88 = v12 + v86
	v90 = v19 + int32(1)
	if l3 != v90 {
		v12 = v88
		v19 = v90
		goto L4
	} else {
		goto L36
	}
L7:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 0, 1))))
	if base.Ui32(v21) <= base.Ui32(int32(239)) {
		goto L11
	} else {
		goto L12
	}
L8:
	;
	v79 = int32(0)
	goto L9
L9:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v12
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v79
	return v19
L10:
	;
	v79 = v12
	goto L9
L11:
	;
	if int32(0) <= base.I32_extend8_s(v21) {
		goto L14
	} else {
		goto L15
	}
L12:
	;
	goto L13
L13:
	;
	if base.Ui32(int32(244)) < base.Ui32(v21) {
		goto L10
	} else {
		goto L28
	}
L14:
	;
	v86 = int32(1)
	goto L6
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(v21) < base.Ui32(int32(194)) {
		goto L10
	} else {
		goto L17
	}
L17:
	;
	if base.Ui32(v21) <= base.Ui32(int32(223)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if base.Ui32(l2) < base.Ui32(v12+int32(2)) {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(l2) < base.Ui32(v12+int32(3)) {
		goto L10
	} else {
		goto L23
	}
L21:
	;
	v35 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-64) <= v35 {
		goto L10
	} else {
		goto L22
	}
L22:
	;
	v86 = int32(2)
	goto L6
L23:
	;
	v42 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-65) < v42 {
		goto L10
	} else {
		goto L24
	}
L24:
	;
	v45 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))))
	if int32(-65) < v45 {
		goto L10
	} else {
		goto L25
	}
L25:
	;
	v48 = int32(3)
	if v21 != int32(224) {
		v86 = v48
		goto L6
	} else {
		goto L26
	}
L26:
	;
	if base.Ui32(v42) <= base.Ui32(int32(-97)) {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	v86 = v48
	goto L6
L28:
	;
	if base.Ui32(l2) < base.Ui32(v12+int32(4)) {
		goto L10
	} else {
		goto L29
	}
L29:
	;
	v58 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 1, 1))))
	if int32(-65) < v58 {
		goto L10
	} else {
		goto L30
	}
L30:
	;
	v61 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 2, 1))))
	if int32(-65) < v61 {
		goto L10
	} else {
		goto L31
	}
L31:
	;
	v64 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v12)), 3, 1))))
	if int32(-65) < v64 {
		goto L10
	} else {
		goto L32
	}
L32:
	;
	if base.B2i32(v21 == int32(240))&base.B2i32(base.Ui32(v58) < base.Ui32(int32(-112))) != 0 {
		goto L10
	} else {
		goto L33
	}
L33:
	;
	v72 = int32(4)
	if v21 != int32(244) {
		v86 = v72
		goto L6
	} else {
		goto L34
	}
L34:
	;
	if base.Ui32(v58) < base.Ui32(int32(-112)) {
		v86 = v72
		goto L6
	} else {
		goto L35
	}
L35:
	;
	goto L10
L36:
	;
	goto L5
}

package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_EncodeCrlSerial(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v10 int32
	_ = v10
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v40 int32
	_ = v40
	var v42 int32
	_ = v42
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v52 int32
	_ = v52
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v85 int32
	_ = v85
	var v96 int32
	_ = v96
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v116 int32
	_ = v116
	var v117 int32
	_ = v117
	var v119 int32
	_ = v119
	var v124 int32
	_ = v124
	var v129 int32
	_ = v129
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	var v139 int32
	_ = v139
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v150 int32
	_ = v150
	var v154 int32
	_ = v154
	var v157 int32
	_ = v157
	var v166 int32
	_ = v166
	var v176 int32
	_ = v176
	v10 = int32(-173)
	if l0 == int32(0) {
		v176 = v10
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v176
L2:
	;
	if l1 < int32(0) {
		v176 = v10
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1 != 0 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v47 = int32(0) - v18
	v48 = int32(128)
	v52 = int32(base.Ui32(v26&v48)>>(uint(int32(7))%32)) - v18
	if base.Ui32(v48) <= base.Ui32(v52) {
		goto L18
	} else {
		goto L19
	}
L5:
	;
	v17 = l0
	v18 = int32(0) - l1
	goto L8
L6:
	;
	goto L7
L7:
	;
	v40 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 2, 1))) = uint8(v40)
	v42 = int32(258)
	*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))) = uint16(v42)
	return int32(3)
L8:
	;
	v26 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v26 != 0 {
		goto L4
	} else {
		goto L10
	}
L9:
	;
	goto L7
L10:
	;
	v27 = int32(1)
	v30 = v18 + v27
	if v30 != 0 {
		v17 = v17 + v27
		v18 = v30
		goto L8
	} else {
		goto L11
	}
L11:
	;
	goto L9
L12:
	;
	if v47 != 0 {
		goto L47
	} else {
		goto L48
	}
L13:
	;
	v157 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v150)), 0, 1))) = uint8(v157)
	v166 = v154
	goto L12
L14:
	;
	v103 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v103)
	if base.Ui32(int32(16777215)) < base.Ui32(v52) {
		v117 = int32(4)
		goto L37
	} else {
		goto L38
	}
L15:
	;
	v102 = v66 + int32(2)
	goto L14
L16:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v52)
	v96 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v96)
	v150 = v96
	v154 = int32(3)
	goto L13
L17:
	;
	if base.Ui32(v47) <= base.Ui32(int32(34)-v66) {
		v102 = v66 + int32(1)
		goto L14
	} else {
		goto L36
	}
L18:
	;
	if base.Ui32(int32(16777215)) < base.Ui32(v52) {
		v66 = int32(5)
		goto L21
	} else {
		goto L22
	}
L19:
	;
	goto L20
L20:
	;
	if v26 < int32(0) {
		goto L29
	} else {
		goto L30
	}
L21:
	;
	if int32(0) <= v26 {
		goto L17
	} else {
		goto L27
	}
L22:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v52) {
		v66 = int32(4)
		goto L21
	} else {
		goto L23
	}
L23:
	;
	if base.Ui32(v52) < base.Ui32(int32(256)) {
		goto L24
	} else {
		goto L25
	}
L24:
	;
	v65 = int32(2)
	goto L26
L25:
	;
	v65 = int32(3)
	goto L26
L26:
	;
	v66 = v65
	goto L21
L27:
	;
	if base.Ui32(v47) <= base.Ui32(int32(33)-v66) {
		goto L15
	} else {
		goto L28
	}
L28:
	;
	return int32(-132)
L29:
	;
	if base.Ui32(v47) <= base.Ui32(int32(32)) {
		goto L16
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	if base.Ui32(int32(33)) < base.Ui32(v47) {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	return int32(-132)
L33:
	;
	return int32(-132)
L34:
	;
	goto L35
L35:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v47)
	v85 = int32(2)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))) = uint8(v85)
	v166 = v85
	goto L12
L36:
	;
	return int32(-132)
L37:
	;
	v119 = v117 | int32(128)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 1, 1))) = uint8(v119)
	v124 = v103
	v129 = v117
	goto L43
L38:
	;
	if base.Ui32(int32(65535)) < base.Ui32(v52) {
		v117 = int32(3)
		goto L37
	} else {
		goto L39
	}
L39:
	;
	if base.Ui32(v52) < base.Ui32(int32(256)) {
		goto L40
	} else {
		goto L41
	}
L40:
	;
	v116 = int32(1)
	goto L42
L41:
	;
	v116 = int32(2)
	goto L42
L42:
	;
	v117 = v116
	goto L37
L43:
	;
	v131 = int32(255)
	v137 = int32(base.Ui32(v52) >> (uint(v129&v131<<(uint(int32(3))%32)-int32(8)) % 32))
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2+v124)), 0, 1))) = uint8(v137)
	v139 = int32(1)
	v140 = v124 + v139
	v142 = v129 - v139
	if v142&v131 != 0 {
		v124 = v140
		v129 = v142
		goto L43
	} else {
		goto L45
	}
L44:
	;
	if int32(0) <= v26 {
		v166 = v102
		goto L12
	} else {
		goto L46
	}
L45:
	;
	goto L44
L46:
	;
	v150 = v140
	v154 = v102
	goto L13
L47:
	;
	base.MemoryCopy(m, l2+v166, v17, v47)
	goto L49
L48:
	;
	goto L49
L49:
	;
	v176 = v166 - v18
	goto L1
}

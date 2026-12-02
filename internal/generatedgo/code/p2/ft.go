package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_ft_boolean_check_syntax_string(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v32 int32
	_ = v32
	var v34 int32
	_ = v34
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v61 int32
	_ = v61
	var v65 int32
	_ = v65
	var v69 int32
	_ = v69
	var v73 int32
	_ = v73
	var v77 int32
	_ = v77
	var v81 int32
	_ = v81
	var v85 int32
	_ = v85
	var v89 int32
	_ = v89
	var v93 int32
	_ = v93
	var v104 int32
	_ = v104
	var v110 int32
	_ = v110
	v6 = int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 84, 4)))
	if v7 != v6 {
		v110 = v6
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v110
L2:
	;
	if l0 == int32(0) {
		v110 = v6
		goto L1
	} else {
		goto L3
	}
L3:
	;
	if l1 != int32(14) {
		v110 = v6
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v14 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v14 != int32(32) {
		goto L5
	} else {
		goto L6
	}
L5:
	;
	v17 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v17 != int32(32) {
		v110 = v6
		goto L1
	} else {
		goto L8
	}
L6:
	;
	goto L7
L7:
	;
	v22 = int32(0)
	goto L9
L8:
	;
	goto L7
L9:
	;
	v27 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v22)), 0, 1))))
	if v27 < int32(0) {
		goto L11
	} else {
		goto L12
	}
L10:
	;
	v110 = int32(0)
	goto L1
L11:
	;
	return int32(1)
L12:
	;
	goto L13
L13:
	;
	v32 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 40, 4)))
	v34 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+v27)), 1, 1))))
	if v34&int32(7) != 0 {
		goto L14
	} else {
		goto L15
	}
L14:
	;
	return int32(1)
L15:
	;
	goto L16
L16:
	;
	switch v22 {
	case 0:
		goto L17
	default:
		goto L19
	case 11:
		goto L18
	}
L17:
	;
	v104 = v22 + int32(1)
	if v104 != int32(15) {
		v22 = v104
		goto L9
	} else {
		goto L54
	}
L18:
	;
	v56 = v27 & int32(255)
	v57 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v56 == v57 {
		goto L26
	} else {
		goto L27
	}
L19:
	;
	v45 = int32(0)
	goto L20
L20:
	;
	v48 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v45)), 0, 1))))
	if v48 == v27&int32(255) {
		goto L22
	} else {
		goto L23
	}
L21:
	;
	goto L17
L22:
	;
	return int32(1)
L23:
	;
	goto L24
L24:
	;
	v53 = v45 + int32(1)
	if v22 != v53 {
		v45 = v53
		goto L20
	} else {
		goto L25
	}
L25:
	;
	goto L21
L26:
	;
	return int32(1)
L27:
	;
	goto L28
L28:
	;
	v61 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 1, 1))))
	if v61 == v56 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	return int32(1)
L30:
	;
	goto L31
L31:
	;
	v65 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 2, 1))))
	if v65 == v56 {
		goto L32
	} else {
		goto L33
	}
L32:
	;
	return int32(1)
L33:
	;
	goto L34
L34:
	;
	v69 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 3, 1))))
	if v69 == v56 {
		goto L35
	} else {
		goto L36
	}
L35:
	;
	return int32(1)
L36:
	;
	goto L37
L37:
	;
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 1))))
	if v73 == v56 {
		goto L38
	} else {
		goto L39
	}
L38:
	;
	return int32(1)
L39:
	;
	goto L40
L40:
	;
	v77 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 5, 1))))
	if v77 == v56 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	return int32(1)
L42:
	;
	goto L43
L43:
	;
	v81 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 6, 1))))
	if v81 == v56 {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(1)
L45:
	;
	goto L46
L46:
	;
	v85 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 7, 1))))
	if v85 == v56 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	return int32(1)
L48:
	;
	goto L49
L49:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 1))))
	if v89 == v56 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	return int32(1)
L51:
	;
	goto L52
L52:
	;
	v93 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 9, 1))))
	if v56 != v93 {
		goto L17
	} else {
		goto L53
	}
L53:
	;
	return int32(1)
L54:
	;
	goto L10
}

package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_tree_search_key(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v39 int32
	_ = v39
	var v41 int32
	_ = v41
	var v42 int32
	_ = v42
	var v43 int32
	_ = v43
	var v44 int32
	_ = v44
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v65 int32
	_ = v65
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v75 int32
	_ = v75
	var v84 int32
	_ = v84
	var v87 int32
	_ = v87
	var v88 int32
	_ = v88
	var v92 int32
	_ = v92
	var v93 int32
	_ = v93
	var v94 int32
	_ = v94
	var v98 int32
	_ = v98
	var v99 int32
	_ = v99
	var v102 int32
	_ = v102
	v7 = int32(0)
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v16 = int32(18539800)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4))) = v16
	if v15 != v16 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	return v7
L2:
	;
	goto L1
L3:
	;
	v26 = l2 + int32(4)
	v30 = v7
	v31 = v15
	v33 = v7
	v34 = v7
	goto L6
L4:
	;
	v84 = v7
	v87 = v7
	v88 = v7
	goto L5
L5:
	;
	switch l4 {
	case 0, 6:
		v94 = v84
		goto L29
	case 1:
		goto L33
	case 2, 7:
		goto L30
	case 3:
		goto L32
	case 4:
		goto L31
	default:
		goto L1
	}
L6:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 0, 4))) = v31
	v39 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v39 != 0 {
		goto L10
	} else {
		goto L11
	}
L7:
	;
	v84 = v63
	v87 = v67
	v88 = v66
	goto L5
L8:
	;
	v65 = base.B2i32(v62 < int32(0))
	if v62 < int32(0) {
		goto L22
	} else {
		goto L23
	}
L9:
	;
	v43 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 280, 4)))
	v44 = m.T0[v43].(func(*base.Module, int32, int32, int32) int32)(m, l5, v42, l1)
	mBase = m.M
	v47 = m.ExcPending
	if v47 != 0 {
		goto L13
	} else {
		goto L14
	}
L10:
	;
	v42 = v31 + v39
	goto L9
L11:
	;
	goto L12
L12:
	;
	v41 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 12, 4)))
	v42 = v41
	goto L9
L13:
	;
	return int32(0)
L14:
	;
	if v44 != 0 {
		v62 = v44
		v63 = v30
		goto L8
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(int32(7)) < base.Ui32(l4) {
		goto L2
	} else {
		goto L16
	}
L16:
	;
	v48 = int32(1)
	v50 = v48 << (uint(l4) % 32)
	if v50&int32(23) != 0 {
		v62 = v48
		v63 = v26
		goto L8
	} else {
		goto L17
	}
L17:
	;
	if v50&int32(192) == int32(0) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	if l4 != int32(3) {
		goto L2
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	v62 = int32(-1)
	v63 = v26
	goto L8
L21:
	;
	v62 = int32(-1)
	v63 = v30
	goto L8
L22:
	;
	v66 = v26
	goto L24
L23:
	;
	v66 = v34
	goto L24
L24:
	;
	if v62 < int32(0) {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v67 = v33
	goto L27
L26:
	;
	v67 = v26
	goto L27
L27:
	;
	v68 = int32(4)
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31+int32(base.Ui32(v62)>>(uint(int32(29))%32))&v68)), 0, 4)))
	if v75 != int32(18539800) {
		v26 = v26 + v68
		v30 = v63
		v31 = v75
		v33 = v67
		v34 = v66
		goto L6
	} else {
		goto L28
	}
L28:
	;
	goto L7
L29:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v94
	if v94 == int32(0) {
		goto L1
	} else {
		goto L40
	}
L30:
	;
	if v84 != 0 {
		goto L37
	} else {
		goto L38
	}
L31:
	;
	v94 = v88
	goto L29
L32:
	;
	v94 = v87
	goto L29
L33:
	;
	if v84 != 0 {
		goto L34
	} else {
		goto L35
	}
L34:
	;
	v92 = v84
	goto L36
L35:
	;
	v92 = v87
	goto L36
L36:
	;
	v94 = v92
	goto L29
L37:
	;
	v93 = v84
	goto L39
L38:
	;
	v93 = v88
	goto L39
L39:
	;
	v94 = v93
	goto L29
L40:
	;
	v98 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v94)), 0, 4)))
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 260, 4)))
	if v99 != 0 {
		goto L41
	} else {
		goto L42
	}
L41:
	;
	return v98 + v99
L42:
	;
	goto L43
L43:
	;
	v102 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v98)), 12, 4)))
	return v102
}

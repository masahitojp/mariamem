package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_X509v3_get_ext_by_NID(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var __phi20 int32
	_ = __phi20
	var v21 int32
	_ = v21
	var __phi21 int32
	_ = __phi21
	var v23 int32
	_ = v23
	var __phi23 int32
	_ = __phi23
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v45 int32
	_ = v45
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v59 int32
	_ = v59
	var v62 int32
	_ = v62
	var v65 int32
	_ = v65
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	var v72 int32
	_ = v72
	var v86 int32
	_ = v86
	v8 = int32(-1)
	if l0 == int32(0) {
		v86 = v8
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v86
L2:
	;
	if l2 < int32(-1) {
		v86 = v8
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if l2 < v13 {
		goto L4
	} else {
		goto L5
	}
L4:
	;
	v16 = l2 + int32(1)
	if base.Ui32(v13) <= base.Ui32(v16) {
		v86 = v8
		goto L1
	} else {
		goto L7
	}
L5:
	;
	goto L6
L6:
	;
	v86 = int32(-1)
	goto L1
L7:
	;
	__phi20 = l2
	__phi21 = v16
	__phi23 = v13
	v20 = __phi20
	v21 = __phi21
	v23 = __phi23
	goto L8
L8:
	;
	if v20 < int32(0) {
		v45 = l0
		goto L10
	} else {
		goto L11
	}
L9:
	;
	goto L6
L10:
	;
	if v45 == int32(0) {
		v70 = v23
		goto L16
	} else {
		goto L17
	}
L11:
	;
	v30 = v21
	v31 = l0
	goto L12
L12:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 16, 4)))
	if v34 == int32(0) {
		v45 = v34
		goto L10
	} else {
		goto L14
	}
L13:
	;
	v45 = v34
	goto L10
L14:
	;
	v37 = int32(1)
	if base.Ui32(v37) < base.Ui32(v30) {
		v30 = v30 - v37
		v31 = v34
		goto L12
	} else {
		goto L15
	}
L15:
	;
	goto L13
L16:
	;
	v72 = v21 + int32(1)
	if v72 < v70 {
		__phi20 = v21
		__phi21 = v72
		__phi23 = v70
		v20 = __phi20
		v21 = __phi21
		v23 = __phi23
		goto L8
	} else {
		goto L28
	}
L17:
	;
	v51 = v45 + int32(4)
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v45)), 20, 4)))
	if v52 != int32(5) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v55 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v51)), 0, 4)))
	if v55 == int32(0) {
		v70 = v23
		goto L16
	} else {
		goto L21
	}
L19:
	;
	v58 = v51
	goto L20
L20:
	;
	v59 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v58)), 0, 4)))
	if v59 == int32(0) {
		v70 = v23
		goto L16
	} else {
		goto L22
	}
L21:
	;
	v58 = v55
	goto L20
L22:
	;
	v62 = F_wolfSSL_OBJ_obj2nid(m, v59)
	mBase = m.M
	v65 = m.ExcPending
	if v65 != 0 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	return int32(0)
L24:
	;
	if v62 == l1 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	return v21
L26:
	;
	goto L27
L27:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v70 = v68
	goto L16
L28:
	;
	goto L9
}

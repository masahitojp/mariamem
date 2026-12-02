package p4

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN10TABLE_LIST21find_underlying_tableEP5TABLE(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v8 int32
	_ = v8
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v42 int32
	_ = v42
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v54 int32
	_ = v54
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 244, 4)))
	if v4 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	if v4 != 0 {
		goto L4
	} else {
		goto L5
	}
L2:
	;
	goto L3
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 132, 4)))
	v15 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 324, 4)))
	if v15 != 0 {
		goto L11
	} else {
		goto L12
	}
L4:
	;
	v8 = int32(0)
	goto L6
L5:
	;
	v8 = l0
	goto L6
L6:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v10 == l1 {
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v12 = v8
	goto L9
L8:
	;
	v12 = int32(0)
	goto L9
L9:
	;
	return v12
L10:
	;
	return v54
L11:
	;
	v16 = v15
	goto L14
L12:
	;
	goto L13
L13:
	;
	v54 = int32(0)
	goto L10
L14:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 244, 4)))
	if v20 == int32(0) {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L13
L16:
	;
	if v46 != 0 {
		v54 = v46
		goto L10
	} else {
		goto L34
	}
L17:
	;
	if v20 != 0 {
		goto L20
	} else {
		goto L21
	}
L18:
	;
	goto L19
L19:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 132, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 324, 4)))
	if v30 != 0 {
		goto L27
	} else {
		goto L28
	}
L20:
	;
	v24 = int32(0)
	goto L22
L21:
	;
	v24 = v16
	goto L22
L22:
	;
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 148, 4)))
	if v26 == l1 {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v28 = v24
	goto L25
L24:
	;
	v28 = int32(0)
	goto L25
L25:
	;
	v46 = v28
	goto L16
L26:
	;
	v46 = v42
	goto L16
L27:
	;
	v31 = v30
	goto L30
L28:
	;
	goto L29
L29:
	;
	v42 = int32(0)
	goto L26
L30:
	;
	v34 = F__ZN10TABLE_LIST21find_underlying_tableEP5TABLE(m, v31, l1)
	mBase = m.M
	if v34 != 0 {
		v42 = v34
		goto L26
	} else {
		goto L32
	}
L31:
	;
	goto L29
L32:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v35 != 0 {
		v31 = v35
		goto L30
	} else {
		goto L33
	}
L33:
	;
	goto L31
L34:
	;
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 4)))
	if v47 != 0 {
		v16 = v47
		goto L14
	} else {
		goto L35
	}
L35:
	;
	goto L15
}
func F__ZN10TABLE_LIST23is_recursive_with_tableEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v5 int32
	_ = v5
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 184, 4)))
	if v2 != 0 {
		v3 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v2)), 128, 1))))
		v5 = v3
	} else {
		v5 = int32(0)
	}
	return v5 & int32(1)
}

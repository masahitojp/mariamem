package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OBJ_nid2ln(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v12 int32
	_ = v12
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v38 int32
	_ = v38
	var v42 int32
	_ = v42
	v5 = int32(-2160)
	goto L3
L1:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529416))), 16, 4)))
	return v42
L2:
	;
	v38 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529396))), 16, 4)))
	return v38
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529376))), 0, 4)))
	if l0 == v8 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529436))), 16, 4)))
	return v34
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529376))), 16, 4)))
	return v12
L6:
	;
	goto L7
L7:
	;
	if v5 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	return int32(0)
L9:
	;
	goto L10
L10:
	;
	v20 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529396))), 0, 4)))
	if v20 == l0 {
		goto L2
	} else {
		goto L11
	}
L11:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529416))), 0, 4)))
	if v24 == l0 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529436))), 0, 4)))
	if l0 != v28 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v5 = v5 + int32(80)
	goto L3
L14:
	;
	goto L15
L15:
	;
	goto L4
}
func F_wolfSSL_OBJ_sn2nid(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v16 int32
	_ = v16
	var v20 int32
	_ = v20
	var v21 int32
	_ = v21
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v35 int32
	_ = v35
	var v36 int32
	_ = v36
	var v42 int32
	_ = v42
	var v45 int32
	_ = v45
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v5 = int32(-2180)
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(0)
L4:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529408))), 0, 4)))
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))))
	if v12 == int32(0) {
		v35 = v11
		v36 = v12
		goto L7
	} else {
		goto L8
	}
L5:
	;
	goto L3
L6:
	;
	if v36-v35 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L7:
	;
	goto L6
L8:
	;
	if v11 != v12 {
		v35 = v11
		v36 = v12
		goto L7
	} else {
		goto L9
	}
L9:
	;
	v16 = int32(1)
	v20 = l0 + v16
	v21 = v8 + v16
	goto L10
L10:
	;
	v24 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 1))))
	v25 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v20)), 0, 1))))
	if v25 == int32(0) {
		v35 = v24
		v36 = v25
		goto L7
	} else {
		goto L12
	}
L11:
	;
	v35 = v24
	v36 = v25
	goto L7
L12:
	;
	v28 = int32(1)
	if v24 == v25 {
		v20 = v20 + v28
		v21 = v21 + v28
		goto L10
	} else {
		goto L13
	}
L13:
	;
	goto L11
L14:
	;
	v42 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5+int32(18529396))), 0, 4)))
	return v42
L15:
	;
	goto L16
L16:
	;
	v45 = v5 + int32(20)
	if v45 != 0 {
		v5 = v45
		goto L4
	} else {
		goto L17
	}
L17:
	;
	goto L5
}

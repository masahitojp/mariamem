package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN6AUTHID5parseEPKcm(m *base.Module, l0 int32, l1 int32, l2 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v30 int32
	_ = v30
	var v36 int64
	_ = v36
	var v44 int32
	_ = v44
	var v48 int32
	_ = v48
	var v52 int64
	_ = v52
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v60 int32
	_ = v60
	v11 = F_strlen(m, l1)
	mBase = m.M
	v18 = v11 + int32(1)
	goto L3
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4))) = l1
	if v30 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L2:
	;
	goto L1
L3:
	;
	v20 = int32(0)
	if v18 == v20 {
		v30 = v20
		goto L2
	} else {
		goto L5
	}
L4:
	;
	v30 = v25
	goto L2
L5:
	;
	v24 = v18 - int32(1)
	v25 = v24 + l1
	v26 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 0, 1))))
	if v26 != int32(64) {
		v18 = v24
		goto L3
	} else {
		goto L6
	}
L6:
	;
	goto L4
L7:
	;
	if base.Ui32(int32(385)) <= base.Ui32(v59) {
		goto L14
	} else {
		goto L15
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = l2
	v36 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 16784344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v36
	v59 = l2
	v60 = base.I32_wrap_i64(int64(base.Ui64(v36) >> (uint(int64(32)) % 64)))
	goto L7
L9:
	;
	goto L10
L10:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 4))) = v30 + int32(1)
	v44 = v30 - l1
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = v44
	v48 = l2 + (v44 ^ int32(-1))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = v48
	if l1 == v30 {
		v57 = v48
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v59 = v44
	v60 = v57
	goto L7
L12:
	;
	if v48 != 0 {
		v57 = v48
		goto L11
	} else {
		goto L13
	}
L13:
	;
	v52 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, 18559344, 0, 8)))
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 8, 8))) = v52
	v57 = base.I32_wrap_i64(int64(base.Ui64(v52) >> (uint(int64(32)) % 64)))
	goto L11
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4))) = int32(384)
	goto L16
L15:
	;
	goto L16
L16:
	;
	if base.Ui32(int32(256)) <= base.Ui32(v60) {
		goto L17
	} else {
		goto L18
	}
L17:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 12, 4))) = int32(255)
	goto L19
L18:
	;
	goto L19
L19:
	;
	return
}

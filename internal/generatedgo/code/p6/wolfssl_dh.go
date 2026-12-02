package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_DH_size(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v19 int32
	_ = v19
	var v31 int32
	_ = v31
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v35 int32
	_ = v35
	var v41 int32
	_ = v41
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v55 int32
	_ = v55
	var v56 int32
	_ = v56
	var v58 int32
	_ = v58
	var v63 int32
	_ = v63
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	v2 = int32(0)
	if l0 == v2 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	goto L3
L3:
	;
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v7 == int32(0) {
		v75 = v2
		goto L4
	} else {
		goto L5
	}
L4:
	;
	return v75
L5:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4)))
	if v10 == int32(0) {
		v75 = v2
		goto L4
	} else {
		goto L6
	}
L6:
	;
	v13 = int32(0)
	if v10 == v13 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v75 = v73
	goto L4
L8:
	;
	v73 = int32(0)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v19 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 2))))
	if v19 == int32(0) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v73 = (v63 + int32(7)) >> (uint(int32(3)) % 32)
	goto L7
L12:
	;
	v63 = v13
	goto L11
L13:
	;
	goto L14
L14:
	;
	v31 = v19<<(uint(int32(2))%32) + v10 + int32(4)
	v33 = v19 << (uint(int32(5)) % 32)
	v34 = v19 + int32(1)
	goto L16
L15:
	;
	if base.Ui32(v35) <= base.Ui32(int32(65535)) {
		goto L20
	} else {
		goto L21
	}
L16:
	;
	v35 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	if v35 != 0 {
		goto L15
	} else {
		goto L18
	}
L17:
	;
	v63 = int32(0)
	goto L11
L18:
	;
	v41 = v34 - int32(1)
	if int32(2) <= v41 {
		v31 = v31 - int32(4)
		v33 = v33 - int32(32)
		v34 = v41
		goto L16
	} else {
		goto L19
	}
L19:
	;
	goto L17
L20:
	;
	v63 = v33 - base.I32_clz(v35)
	goto L11
L21:
	;
	goto L22
L22:
	;
	if v35 < int32(0) {
		v63 = v33
		goto L11
	} else {
		goto L23
	}
L23:
	;
	v52 = v35
	v53 = v33
	goto L24
L24:
	;
	v55 = int32(1)
	v56 = v53 - v55
	v58 = v52 << (uint(v55) % 32)
	if int32(0) <= v58 {
		v52 = v58
		v53 = v56
		goto L24
	} else {
		goto L26
	}
L25:
	;
	v63 = v56
	goto L11
L26:
	;
	goto L25
}

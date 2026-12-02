package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wc_RsaPSS_CheckPadding(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v17 int32
	_ = v17
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v38 int32
	_ = v38
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v57 int32
	_ = v57
	var v59 int32
	_ = v59
	var v66 int32
	_ = v66
	var v67 int32
	_ = v67
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v75 int32
	_ = v75
	var v80 int32
	_ = v80
	var v85 int32
	_ = v85
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	v9 = m.G0
	v11 = v9 - int32(144)
	m.G0 = v11
	v13 = int32(-173)
	v17 = l4 - int32(1)
	if base.Ui32(v17) <= base.Ui32(int32(19)) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if l0 == int32(0) {
		v90 = v13
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v24 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17<<(uint(int32(2))%32)+int32(15988176))), 0, 4)))
	v25 = v24
	goto L4
L3:
	;
	v25 = v13
	goto L4
L4:
	;
	goto L1
L5:
	;
	m.G0 = v11 + int32(144)
	return v90
L6:
	;
	if l2 == int32(0) {
		v90 = v13
		goto L5
	} else {
		goto L7
	}
L7:
	;
	if v25 < int32(0) {
		v90 = v13
		goto L5
	} else {
		goto L8
	}
L8:
	;
	if l1 != v25 {
		v90 = v13
		goto L5
	} else {
		goto L9
	}
L9:
	;
	if l1<<(uint(int32(1))%32) != l3 {
		goto L10
	} else {
		goto L11
	}
L10:
	;
	v90 = int32(-250)
	goto L5
L11:
	;
	goto L12
L12:
	;
	v38 = l3 + int32(8)
	if base.Ui32(int32(136)) < base.Ui32(v38) {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v90 = int32(-132)
	goto L5
L14:
	;
	goto L15
L15:
	;
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 8))) = int64(0)
	v45 = v11 | int32(8)
	v46 = int32(0)
	v47 = base.B2i32(l1 == v46)
	if v47 == v46 {
		goto L16
	} else {
		goto L17
	}
L16:
	;
	base.MemoryCopy(m, v45, l0, l1)
	goto L18
L17:
	;
	goto L18
L18:
	;
	if v47 == int32(0) {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	base.MemoryCopy(m, l1+v45, l2, l1)
	goto L21
L20:
	;
	goto L21
L21:
	;
	v57 = F_wc_Hash_ex(m, l4, v11, v38, v11, l1, int32(0), int32(-2))
	mBase = m.M
	goto L22
L22:
	;
	if v57 != 0 {
		v90 = v57
		goto L5
	} else {
		goto L23
	}
L23:
	;
	v59 = int32(0)
	if l1 == v59 {
		v85 = v59
		goto L25
	} else {
		goto L26
	}
L24:
	;
	if v85 != 0 {
		goto L33
	} else {
		goto L34
	}
L25:
	;
	goto L24
L26:
	;
	v66 = v11
	v67 = l1 + l2
	v68 = l1
	goto L27
L27:
	;
	v72 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v66)), 0, 1))))
	v73 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v67)), 0, 1))))
	if v72 == v73 {
		goto L29
	} else {
		goto L30
	}
L28:
	;
	v85 = v72 - v73
	goto L25
L29:
	;
	v75 = int32(1)
	v80 = v68 - v75
	if v80 != 0 {
		v66 = v66 + v75
		v67 = v67 + v75
		v68 = v80
		goto L27
	} else {
		goto L32
	}
L30:
	;
	goto L31
L31:
	;
	goto L28
L32:
	;
	v85 = v59
	goto L25
L33:
	;
	v88 = int32(-193)
	goto L35
L34:
	;
	v88 = v59
	goto L35
L35:
	;
	v90 = v88
	goto L5
}

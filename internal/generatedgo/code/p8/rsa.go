package p8

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_RsaMGF1(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v41 int32
	_ = v41
	var v45 int32
	_ = v45
	var v46 int32
	_ = v46
	var v48 int32
	_ = v48
	var v56 int32
	_ = v56
	var v57 int32
	_ = v57
	var v68 int32
	_ = v68
	var v76 int32
	_ = v76
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v86 int32
	_ = v86
	var v91 int32
	_ = v91
	var v101 int32
	_ = v101
	var v113 int32
	_ = v113
	var v123 int32
	_ = v123
	var v127 int32
	_ = v127
	var v131 int32
	_ = v131
	var v137 int32
	_ = v137
	v6 = int32(0)
	v14 = m.G0
	v16 = v14 - int32(1024)
	m.G0 = v16
	v21 = l0 - int32(1)
	if base.Ui32(v21) <= base.Ui32(int32(19)) {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v16 + int32(1024)
	return v137
L2:
	;
	if v29 < int32(0) {
		v137 = v29
		goto L1
	} else {
		goto L6
	}
L3:
	;
	v28 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21<<(uint(int32(2))%32)+int32(15990320))), 0, 4)))
	v29 = v28
	goto L5
L4:
	;
	v29 = int32(-173)
	goto L5
L5:
	;
	goto L2
L6:
	;
	v32 = int32(68)
	v36 = l2 + int32(4)
	if base.B2i32(base.Ui32(v29) < base.Ui32(int32(69)))&base.B2i32(base.Ui32(v36) <= base.Ui32(v32)) != 0 {
		v45 = v32
		goto L7
	} else {
		goto L8
	}
L7:
	;
	v46 = l2 + v16
	if v29 != 0 {
		goto L13
	} else {
		goto L14
	}
L8:
	;
	if base.Ui32(v29) < base.Ui32(v36) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v41 = v36
	goto L11
L10:
	;
	v41 = v29
	goto L11
L11:
	;
	if base.Ui32(v41) <= base.Ui32(int32(1024)) {
		v45 = v41
		goto L7
	} else {
		goto L12
	}
L12:
	;
	v137 = int32(-173)
	goto L1
L13:
	;
	v48 = v29 - int32(1)
	v56 = v6
	v57 = v6
	goto L16
L14:
	;
	goto L15
L15:
	;
	if l4 != 0 {
		goto L33
	} else {
		goto L34
	}
L16:
	;
	if l2 != 0 {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v137 = int32(0)
	goto L1
L18:
	;
	base.MemoryCopy(m, v16, l1, l2)
	goto L20
L19:
	;
	goto L20
L20:
	;
	v68 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(base.Ui32((v56^base.I32_rotr(v56, int32(16)))&int32(-16711936))>>(uint(v68)%32)) ^ base.I32_rotr(v56, v68)
	v76 = F_wc_Hash_ex(m, l0, v16, v36, v16, v45, int32(0), int32(-2))
	mBase = m.M
	goto L21
L21:
	;
	if v76 != 0 {
		v137 = v76
		goto L1
	} else {
		goto L22
	}
L22:
	;
	if base.Ui32(v57) < base.Ui32(l4) {
		goto L23
	} else {
		goto L24
	}
L23:
	;
	v82 = l4 + (v57 ^ int32(-1))
	if base.Ui32(v82) < base.Ui32(v48) {
		goto L26
	} else {
		goto L27
	}
L24:
	;
	v91 = v57
	goto L25
L25:
	;
	if base.Ui32(v91) < base.Ui32(l4) {
		v56 = v56 + int32(1)
		v57 = v91
		goto L16
	} else {
		goto L32
	}
L26:
	;
	v84 = v82
	goto L28
L27:
	;
	v84 = v48
	goto L28
L28:
	;
	v86 = v84 + int32(1)
	if v86 != 0 {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	base.MemoryCopy(m, l3+v57, v16, v86)
	goto L31
L30:
	;
	goto L31
L31:
	;
	v91 = v86 + v57
	goto L25
L32:
	;
	goto L17
L33:
	;
	v101 = v6
	goto L36
L34:
	;
	goto L35
L35:
	;
	if l2 != 0 {
		goto L43
	} else {
		goto L44
	}
L36:
	;
	if l2 != 0 {
		goto L38
	} else {
		goto L39
	}
L37:
	;
	v137 = v123
	goto L1
L38:
	;
	base.MemoryCopy(m, v16, l1, l2)
	goto L40
L39:
	;
	goto L40
L40:
	;
	v113 = int32(8)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = int32(base.Ui32((v101^base.I32_rotr(v101, int32(16)))&int32(-16711936))>>(uint(v113)%32)) ^ base.I32_rotr(v101, v113)
	v123 = F_wc_Hash_ex(m, l0, v16, v36, v16, v45, int32(0), int32(-2))
	mBase = m.M
	goto L41
L41:
	;
	if v123 == int32(0) {
		v101 = v101 + int32(1)
		goto L36
	} else {
		goto L42
	}
L42:
	;
	goto L37
L43:
	;
	base.MemoryCopy(m, v16, l1, l2)
	goto L45
L44:
	;
	goto L45
L45:
	;
	v127 = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v46)), 0, 4))) = v127
	v131 = F_wc_Hash_ex(m, l0, v16, v36, v16, v45, v127, int32(-2))
	mBase = m.M
	goto L46
L46:
	;
	v137 = v131
	goto L1
}

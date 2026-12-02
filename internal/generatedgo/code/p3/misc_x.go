package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_X509PrintSerial_ex(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	mBase := m.M
	_ = mBase
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v47 int32
	_ = v47
	var v48 int32
	_ = v48
	var v53 int32
	_ = v53
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v68 int32
	_ = v68
	var v72 int32
	_ = v72
	var v79 int32
	_ = v79
	var v82 int32
	_ = v82
	var v83 int32
	_ = v83
	var v85 int32
	_ = v85
	var v87 int32
	_ = v87
	var v89 int32
	_ = v89
	var v99 int32
	_ = v99
	var v100 int32
	_ = v100
	var v107 int32
	_ = v107
	var v115 int32
	_ = v115
	var v116 int32
	_ = v116
	v11 = m.G0
	v13 = v11 - int32(144)
	m.G0 = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 48, 4))) = l4
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 52, 4))) = int32(8951523)
	v24 = F_snprintf(m, v13-int32(-64), int32(80), int32(8806924), v13+int32(48))
	mBase = m.M
	v25 = m.ExcPending
	if v25 != 0 {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v13 + int32(144)
	return
L2:
	;
	return
L3:
	;
	if int32(79) < v24 {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v30 = F_wolfSSL_BIO_write(m, l0, v13-int32(-64), v24)
	mBase = m.M
	v31 = m.ExcPending
	if v31 != 0 {
		goto L2
	} else {
		goto L5
	}
L5:
	;
	if v30 <= int32(0) {
		goto L1
	} else {
		goto L6
	}
L6:
	;
	if int32(2) <= l2 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v115 = F_wolfSSL_BIO_write(m, l0, v13-int32(-64), v107)
	mBase = m.M
	v116 = m.ExcPending
	if v116 != 0 {
		goto L2
	} else {
		goto L26
	}
L8:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 20, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 16, 4))) = l4 + int32(4)
	v47 = F_snprintf(m, v13-int32(-64), int32(80), int32(8505375), v13+int32(16))
	mBase = m.M
	v48 = m.ExcPending
	if v48 != 0 {
		goto L2
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	v89 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 36, 4))) = v89
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 32, 4))) = base.I32_extend8_s(v89)
	v99 = F_snprintf(m, v13-int32(-64), int32(80), int32(8949422), v13+int32(32))
	mBase = m.M
	v100 = m.ExcPending
	if v100 != 0 {
		goto L2
	} else {
		goto L24
	}
L11:
	;
	if int32(79) < v47 {
		goto L1
	} else {
		goto L12
	}
L12:
	;
	if l3 != 0 {
		goto L13
	} else {
		goto L14
	}
L13:
	;
	v53 = int32(8807751)
	goto L15
L14:
	;
	v53 = int32(8951523)
	goto L15
L15:
	;
	v61 = v47
	v63 = int32(0)
	goto L16
L16:
	;
	v68 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1+v63)), 0, 1))))
	if v63 < l2-int32(1) {
		goto L18
	} else {
		goto L19
	}
L17:
	;
	v107 = v85
	goto L7
L18:
	;
	v72 = v53
	goto L20
L19:
	;
	v72 = int32(8951472)
	goto L20
L20:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 4, 4))) = v72
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4))) = v68
	v79 = int32(80) - v61
	v82 = F_snprintf(m, v13-int32(-64)+v61, v79, int32(8505476), v13)
	mBase = m.M
	v83 = m.ExcPending
	if v83 != 0 {
		goto L2
	} else {
		goto L21
	}
L21:
	;
	if v79 <= v82 {
		goto L1
	} else {
		goto L22
	}
L22:
	;
	v85 = v82 + v61
	v87 = v63 + int32(1)
	if l2 != v87 {
		v61 = v85
		v63 = v87
		goto L16
	} else {
		goto L23
	}
L23:
	;
	goto L17
L24:
	;
	if int32(79) < v99 {
		goto L1
	} else {
		goto L25
	}
L25:
	;
	v107 = v99
	goto L7
L26:
	;
	goto L1
}

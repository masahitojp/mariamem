package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_X509CRLPrintSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v55 int32
	_ = v55
	var v63 int32
	_ = v63
	var v70 int32
	_ = v70
	var v74 int32
	_ = v74
	var v78 int32
	_ = v78
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v102 int32
	_ = v102
	var v103 int32
	_ = v103
	var v106 int32
	_ = v106
	var v109 int32
	_ = v109
	var v112 int32
	_ = v112
	var v115 int32
	_ = v115
	var v118 int32
	_ = v118
	var v119 int32
	_ = v119
	var v120 int32
	_ = v120
	var v121 int32
	_ = v121
	var v122 int32
	_ = v122
	var v126 int32
	_ = v126
	var v132 int32
	_ = v132
	v5 = int32(0)
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v11 == v5 {
		v132 = v5
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v132
L2:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 4, 4)))
	if v14 == int32(0) {
		v132 = v5
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 268, 4)))
	if v18 <= int32(0) {
		v132 = int32(1)
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 272, 4)))
	if v21 <= int32(1296794134) {
		goto L19
	} else {
		goto L20
	}
L5:
	;
	v102 = int32(0)
	v103 = F_wolfSSL_Malloc(m, v18)
	mBase = m.M
	v106 = m.ExcPending
	if v106 != 0 {
		goto L43
	} else {
		goto L44
	}
L6:
	;
	v55 = int32(0)
	goto L32
L7:
	;
	v98 = int32(912)
	goto L5
L8:
	;
	v98 = int32(796)
	goto L5
L9:
	;
	v98 = int32(795)
	goto L5
L10:
	;
	v98 = int32(793)
	goto L5
L11:
	;
	v98 = int32(416)
	goto L5
L12:
	;
	v98 = int32(670)
	goto L5
L13:
	;
	v98 = int32(669)
	goto L5
L14:
	;
	v98 = int32(668)
	goto L5
L15:
	;
	v98 = int32(671)
	goto L5
L16:
	;
	v98 = int32(65)
	goto L5
L17:
	;
	v98 = int32(99)
	goto L5
L18:
	;
	goto L6
L19:
	;
	if v21 == int32(826901015) {
		goto L11
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	switch v21 - int32(2025223200) {
	case 0:
		v98 = int32(9)
		goto L5
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L18
	case 6:
		goto L17
	case 7:
		goto L16
	case 8:
		goto L7
	case 9:
		goto L14
	case 12:
		goto L15
	case 14:
		goto L13
	case 15:
		goto L12
	default:
		goto L25
	}
L22:
	;
	if v21 == int32(1246462487) {
		goto L8
	} else {
		goto L23
	}
L23:
	;
	if v21 != int32(1280016919) {
		goto L18
	} else {
		goto L24
	}
L24:
	;
	v98 = int32(794)
	goto L5
L25:
	;
	if v21 == int32(1296794135) {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	if v21 == int32(1330348567) {
		goto L10
	} else {
		goto L27
	}
L27:
	;
	goto L18
L28:
	;
	v91 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v90)), 0, 4)))
	v98 = v91
	goto L5
L29:
	;
	v90 = v55 + int32(18527236)
	goto L28
L30:
	;
	v90 = v55 + int32(18527256)
	goto L28
L31:
	;
	v90 = v55 + int32(18527276)
	goto L28
L32:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(18527220))), 0, 4)))
	if v21 != v63 {
		goto L34
	} else {
		goto L35
	}
L33:
	;
	v90 = v55 + int32(18527216)
	goto L28
L34:
	;
	if v55 == int32(2160) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	goto L36
L36:
	;
	goto L33
L37:
	;
	v98 = int32(-1)
	goto L5
L38:
	;
	goto L39
L39:
	;
	v70 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(18527240))), 0, 4)))
	if v70 == v21 {
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v74 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(18527260))), 0, 4)))
	if v74 == v21 {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v55+int32(18527280))), 0, 4)))
	if v78 == v21 {
		goto L31
	} else {
		goto L42
	}
L42:
	;
	v55 = v55 + int32(80)
	goto L32
L43:
	;
	return int32(0)
L44:
	;
	if v103 == int32(0) {
		v132 = v102
		goto L1
	} else {
		goto L45
	}
L45:
	;
	v109 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	if v109 == int32(0) {
		v122 = v102
		goto L46
	} else {
		goto L47
	}
L46:
	;
	F_wolfSSL_Free(m, v103)
	mBase = m.M
	v126 = m.ExcPending
	if v126 != 0 {
		goto L43
	} else {
		goto L54
	}
L47:
	;
	v112 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 4, 4)))
	if v112 == int32(0) {
		v122 = v102
		goto L46
	} else {
		goto L48
	}
L48:
	;
	v115 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v109)), 268, 4)))
	if v18 < v115 {
		v122 = v102
		goto L46
	} else {
		goto L49
	}
L49:
	;
	if v115 != 0 {
		goto L50
	} else {
		goto L51
	}
L50:
	;
	base.MemoryCopy(m, v103, v112, v115)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v118 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v119 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v118)), 268, 4)))
	v120 = F_X509PrintSignature_ex(m, l0, v103, v119, v98, l2, l3)
	mBase = m.M
	v121 = m.ExcPending
	if v121 != 0 {
		goto L43
	} else {
		goto L53
	}
L53:
	;
	v122 = v120
	goto L46
L54:
	;
	v132 = v122
	goto L1
}

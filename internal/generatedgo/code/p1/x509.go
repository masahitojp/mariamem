package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_X509PrintSignature(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v60 int32
	_ = v60
	var v64 int32
	_ = v64
	var v68 int32
	_ = v68
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v88 int32
	_ = v88
	var v90 int32
	_ = v90
	var v93 int32
	_ = v93
	var v99 int32
	_ = v99
	var v101 int32
	_ = v101
	var v103 int32
	_ = v103
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v108 int32
	_ = v108
	var v113 int32
	_ = v113
	v5 = int32(0)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	if v5 < v10 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 112, 4)))
	if v13 <= int32(1296794134) {
		goto L18
	} else {
		goto L19
	}
L2:
	;
	v113 = int32(1)
	goto L3
L3:
	;
	return v113
L4:
	;
	v90 = F_wolfSSL_Malloc(m, v10)
	mBase = m.M
	v93 = m.ExcPending
	if v93 != 0 {
		goto L42
	} else {
		goto L43
	}
L5:
	;
	v47 = v5
	goto L31
L6:
	;
	v88 = int32(912)
	goto L4
L7:
	;
	v88 = int32(796)
	goto L4
L8:
	;
	v88 = int32(795)
	goto L4
L9:
	;
	v88 = int32(793)
	goto L4
L10:
	;
	v88 = int32(416)
	goto L4
L11:
	;
	v88 = int32(670)
	goto L4
L12:
	;
	v88 = int32(669)
	goto L4
L13:
	;
	v88 = int32(668)
	goto L4
L14:
	;
	v88 = int32(671)
	goto L4
L15:
	;
	v88 = int32(65)
	goto L4
L16:
	;
	v88 = int32(99)
	goto L4
L17:
	;
	goto L5
L18:
	;
	if v13 == int32(826901015) {
		goto L10
	} else {
		goto L21
	}
L19:
	;
	goto L20
L20:
	;
	switch v13 - int32(2025223200) {
	case 0:
		v88 = int32(9)
		goto L4
	case 1, 2, 3, 4, 5, 10, 11, 13:
		goto L17
	case 6:
		goto L16
	case 7:
		goto L15
	case 8:
		goto L6
	case 9:
		goto L13
	case 12:
		goto L14
	case 14:
		goto L12
	case 15:
		goto L11
	default:
		goto L24
	}
L21:
	;
	if v13 == int32(1246462487) {
		goto L7
	} else {
		goto L22
	}
L22:
	;
	if v13 != int32(1280016919) {
		goto L17
	} else {
		goto L23
	}
L23:
	;
	v88 = int32(794)
	goto L4
L24:
	;
	if v13 == int32(1296794135) {
		goto L8
	} else {
		goto L25
	}
L25:
	;
	if v13 == int32(1330348567) {
		goto L9
	} else {
		goto L26
	}
L26:
	;
	goto L17
L27:
	;
	v81 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v80)), 0, 4)))
	v88 = v81
	goto L4
L28:
	;
	v80 = v47 + int32(18527236)
	goto L27
L29:
	;
	v80 = v47 + int32(18527256)
	goto L27
L30:
	;
	v80 = v47 + int32(18527276)
	goto L27
L31:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18527220))), 0, 4)))
	if v13 != v52 {
		goto L33
	} else {
		goto L34
	}
L32:
	;
	v80 = v47 + int32(18527216)
	goto L27
L33:
	;
	if v47 == int32(2160) {
		goto L36
	} else {
		goto L37
	}
L34:
	;
	goto L35
L35:
	;
	goto L32
L36:
	;
	return int32(0)
L37:
	;
	goto L38
L38:
	;
	v60 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18527240))), 0, 4)))
	if v60 == v13 {
		goto L28
	} else {
		goto L39
	}
L39:
	;
	v64 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18527260))), 0, 4)))
	if v64 == v13 {
		goto L29
	} else {
		goto L40
	}
L40:
	;
	v68 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47+int32(18527280))), 0, 4)))
	if v68 == v13 {
		goto L30
	} else {
		goto L41
	}
L41:
	;
	v47 = v47 + int32(80)
	goto L31
L42:
	;
	return int32(0)
L43:
	;
	if v90 == int32(0) {
		goto L44
	} else {
		goto L45
	}
L44:
	;
	return int32(0)
L45:
	;
	goto L46
L46:
	;
	v99 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	if v99 <= v10 {
		goto L47
	} else {
		goto L48
	}
L47:
	;
	if v99 != 0 {
		goto L50
	} else {
		goto L51
	}
L48:
	;
	v106 = int32(0)
	goto L49
L49:
	;
	F_wolfSSL_Free(m, v90)
	mBase = m.M
	v108 = m.ExcPending
	if v108 != 0 {
		goto L42
	} else {
		goto L54
	}
L50:
	;
	v101 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 104, 4)))
	base.MemoryCopy(m, v90, v101, v99)
	goto L52
L51:
	;
	goto L52
L52:
	;
	v103 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 108, 4)))
	v104 = F_X509PrintSignature_ex(m, l0, v90, v103, v88, l2, l3)
	mBase = m.M
	v105 = m.ExcPending
	if v105 != 0 {
		goto L42
	} else {
		goto L53
	}
L53:
	;
	v106 = v104
	goto L49
L54:
	;
	v113 = v106
	goto L3
}

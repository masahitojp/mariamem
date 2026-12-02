package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_RSA_bits(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v17 int32
	_ = v17
	var v30 int32
	_ = v30
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v34 int32
	_ = v34
	var v40 int32
	_ = v40
	var v51 int32
	_ = v51
	var v52 int32
	_ = v52
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v57 int32
	_ = v57
	var v62 int32
	_ = v62
	var v68 int32
	_ = v68
	var v70 int32
	_ = v70
	v2 = int32(0)
	if l0 == v2 {
		v70 = v2
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v70
L2:
	;
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v5 == int32(0) {
		v70 = v2
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v5)), 4, 4)))
	if v8 == int32(0) {
		v70 = v2
		goto L1
	} else {
		goto L4
	}
L4:
	;
	if v8 == int32(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	v70 = v68
	goto L1
L6:
	;
	v68 = int32(0)
	goto L5
L7:
	;
	goto L8
L8:
	;
	v17 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 2))))
	if v17 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L9:
	;
	v68 = int32(0)
	goto L5
L10:
	;
	goto L11
L11:
	;
	v30 = v17<<(uint(int32(2))%32) + v8 + int32(4)
	v32 = v17 << (uint(int32(5)) % 32)
	v33 = v17 + int32(1)
	goto L13
L12:
	;
	if base.Ui32(v34) <= base.Ui32(int32(65535)) {
		goto L17
	} else {
		goto L18
	}
L13:
	;
	v34 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 4)))
	if v34 != 0 {
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v68 = int32(0)
	goto L5
L15:
	;
	v40 = v33 - int32(1)
	if int32(2) <= v40 {
		v30 = v30 - int32(4)
		v32 = v32 - int32(32)
		v33 = v40
		goto L13
	} else {
		goto L16
	}
L16:
	;
	goto L14
L17:
	;
	v68 = v32 - base.I32_clz(v34)
	goto L5
L18:
	;
	goto L19
L19:
	;
	if int32(0) <= v34 {
		goto L20
	} else {
		goto L21
	}
L20:
	;
	v51 = v34
	v52 = v32
	goto L23
L21:
	;
	v62 = v32
	goto L22
L22:
	;
	v68 = v62
	goto L5
L23:
	;
	v54 = int32(1)
	v55 = v52 - v54
	v57 = v51 << (uint(v54) % 32)
	if int32(0) <= v57 {
		v51 = v57
		v52 = v55
		goto L23
	} else {
		goto L25
	}
L24:
	;
	v62 = v55
	goto L22
L25:
	;
	goto L24
}
func F_wolfSSL_RSA_sign(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	if l4 == int32(0) {
		return int32(0)
	} else {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = int32(1024)
		v16 = F_wolfSSL_RSA_sign_mgf(m, l0, l1, l2, l3, l4, l5, int32(1), int32(0), l0, int32(-1))
		mBase = m.M
		v19 = m.ExcPending
		if v19 != 0 {
			return int32(0)
		} else {
			return v16
		}
	}
}
func F_wolfssl_rsa_sig_encode(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v16 int32
	_ = v16
	var v21 int32
	_ = v21
	var v42 int32
	_ = v42
	var v44 int32
	_ = v44
	var v45 int32
	_ = v45
	var v48 int32
	_ = v48
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v78 int32
	_ = v78
	var v80 int32
	_ = v80
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v87 int32
	_ = v87
	var v90 int32
	_ = v90
	var v97 int32
	_ = v97
	var v104 int32
	_ = v104
	var v105 int32
	_ = v105
	var v106 int32
	_ = v106
	var v123 int32
	_ = v123
	v7 = int32(0)
	v16 = base.B2i32(l1 != v7) & base.B2i32(l3 != v7) & base.B2i32(l4 != v7)
	if l5 != 0 {
		v44 = v16
		v45 = v7
		goto L2
	} else {
		goto L3
	}
L1:
	;
	return v123
L2:
	;
	if l5 != 0 {
		goto L23
	} else {
		goto L24
	}
L3:
	;
	if l0 == int32(0) {
		v44 = v16
		v45 = v7
		goto L2
	} else {
		goto L4
	}
L4:
	;
	if v16 == int32(0) {
		v44 = v16
		v45 = v7
		goto L2
	} else {
		goto L5
	}
L5:
	;
	v21 = int32(0)
	if l0 <= int32(1095) {
		goto L16
	} else {
		goto L17
	}
L6:
	;
	v44 = int32(1)
	v45 = v42
	goto L2
L7:
	;
	v42 = int32(2092137200)
	goto L6
L8:
	;
	v42 = int32(2092137203)
	goto L6
L9:
	;
	v42 = int32(2092137202)
	goto L6
L10:
	;
	v42 = int32(2092137213)
	goto L6
L11:
	;
	v42 = int32(2092137209)
	goto L6
L12:
	;
	v42 = int32(2092137208)
	goto L6
L13:
	;
	v42 = int32(2092137211)
	goto L6
L14:
	;
	v42 = int32(2092137214)
	goto L6
L15:
	;
	if l0 != int32(64) {
		v123 = v21
		goto L1
	} else {
		goto L21
	}
L16:
	;
	switch l0 - int32(672) {
	case 0:
		goto L13
	case 1:
		goto L12
	case 2:
		goto L11
	case 3:
		goto L14
	default:
		goto L19
	}
L17:
	;
	goto L18
L18:
	;
	switch l0 - int32(1096) {
	case 0:
		goto L10
	case 1:
		goto L9
	case 2:
		goto L8
	case 3:
		goto L7
	default:
		v123 = v21
		goto L1
	}
L19:
	;
	if l0 != int32(40) {
		goto L15
	} else {
		goto L20
	}
L20:
	;
	v42 = int32(55217117)
	goto L6
L21:
	;
	v42 = int32(2097410353)
	goto L6
L22:
	;
	v123 = int32(1)
	goto L1
L23:
	;
	if l5 == int32(0) {
		v123 = v44
		goto L1
	} else {
		goto L53
	}
L24:
	;
	if v44 == int32(0) {
		goto L23
	} else {
		goto L25
	}
L25:
	;
	v48 = int32(0)
	v50 = m.G0
	v52 = v50 - int32(192)
	m.G0 = v52
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 4))) = v48
	base.MemoryFill(m, v52+int32(80), v48, int32(100))
	switch v45 - int32(2092137208) {
	case 0:
		goto L33
	case 1:
		goto L30
	case 2, 5:
		v83 = v48
		goto L27
	case 3:
		goto L34
	case 4:
		goto L31
	case 6:
		goto L35
	case 7:
		goto L32
	default:
		goto L36
	}
L26:
	;
	if v106 == int32(0) {
		goto L50
	} else {
		goto L51
	}
L27:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 128, 4))) = v83
	if l3 == l1 {
		goto L41
	} else {
		goto L42
	}
L28:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 132, 4))) = v81
	v83 = v80
	goto L27
L29:
	;
	v80 = v78
	v81 = int32(9)
	goto L28
L30:
	;
	v78 = int32(15937866)
	goto L29
L31:
	;
	v78 = int32(15937857)
	goto L29
L32:
	;
	v78 = int32(15937848)
	goto L29
L33:
	;
	v78 = int32(15937839)
	goto L29
L34:
	;
	v78 = int32(15937830)
	goto L29
L35:
	;
	v78 = int32(15937821)
	goto L29
L36:
	;
	if v45 == int32(55217117) {
		goto L37
	} else {
		goto L38
	}
L37:
	;
	v80 = int32(15937808)
	v81 = int32(8)
	goto L28
L38:
	;
	goto L39
L39:
	;
	if v45 != int32(2097410353) {
		v83 = v48
		goto L27
	} else {
		goto L40
	}
L40:
	;
	v80 = int32(15937816)
	v81 = int32(5)
	goto L28
L41:
	;
	if l2 != 0 {
		goto L44
	} else {
		goto L45
	}
L42:
	;
	v87 = l1
	goto L43
L43:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 172, 4))) = l2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 168, 4))) = v87
	v90 = int32(0)
	v97 = F_SizeASN_Items(m, int32(15938624), v52+int32(80), int32(5), v52+int32(76))
	mBase = m.M
	if v97 == v90 {
		goto L47
	} else {
		goto L48
	}
L44:
	;
	base.MemoryCopy(m, v52, l1, l2)
	goto L46
L45:
	;
	goto L46
L46:
	;
	v87 = v52
	goto L43
L47:
	;
	v104 = F_SetASN_Items(m, int32(15938624), v52+int32(80), int32(5), l3)
	mBase = m.M
	v105 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 76, 4)))
	v106 = v105
	goto L49
L48:
	;
	v106 = v90
	goto L49
L49:
	;
	m.G0 = v52 + int32(192)
	goto L26
L50:
	;
	return int32(0)
L51:
	;
	goto L52
L52:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v106
	goto L22
L53:
	;
	if v44 == int32(0) {
		v123 = v44
		goto L1
	} else {
		goto L54
	}
L54:
	;
	if l2 != 0 {
		goto L55
	} else {
		goto L56
	}
L55:
	;
	base.MemoryCopy(m, l3, l1, l2)
	goto L57
L56:
	;
	goto L57
L57:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l2
	goto L22
}

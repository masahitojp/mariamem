package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_ERR_print_errors(m *base.Module, l0 int32) {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v31 int32
	_ = v31
	var v61 int32
	_ = v61
	var v63 int32
	_ = v63
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v76 int32
	_ = v76
	var v81 int32
	_ = v81
	var v83 int32
	_ = v83
	var v84 int32
	_ = v84
	var v89 int32
	_ = v89
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v120 int32
	_ = v120
	var v134 int32
	_ = v134
	var v137 int32
	_ = v137
	var v140 int32
	_ = v140
	var v142 int32
	_ = v142
	var v148 int32
	_ = v148
	var v149 int32
	_ = v149
	var v151 int32
	_ = v151
	var v154 int32
	_ = v154
	var v155 int32
	_ = v155
	var v156 int32
	_ = v156
	var v159 int32
	_ = v159
	var v162 int32
	_ = v162
	var v164 int32
	_ = v164
	var v166 int32
	_ = v166
	var v170 int32
	_ = v170
	var v176 int32
	_ = v176
	var v206 int32
	_ = v206
	var v208 int32
	_ = v208
	var v214 int32
	_ = v214
	var v216 int32
	_ = v216
	var v221 int32
	_ = v221
	var v230 int32
	_ = v230
	var v231 int32
	_ = v231
	v2 = int32(0)
	v5 = m.G0
	v7 = v5 - int32(192)
	m.G0 = v7
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 188, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 184, 4))) = v2
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 180, 4))) = v2
	if l0 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v17 = v7 + int32(188)
	v19 = v7 + int32(184)
	v21 = v7 + int32(180)
	v25 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v25 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	goto L3
L3:
	;
	m.G0 = v7 + int32(192)
	return
L4:
	;
	if int32(0) <= v76 {
		goto L28
	} else {
		goto L29
	}
L5:
	;
	goto L10
L6:
	;
	v76 = int32(-106)
	goto L7
L7:
	;
	goto L4
L8:
	;
	v71 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v76 = v69
	goto L7
L9:
	;
	if v31 == int32(0) {
		v69 = int32(-192)
		goto L8
	} else {
		goto L18
	}
L10:
	;
	v31 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	goto L9
L18:
	;
	if v17 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 4))) = v31 + int32(92)
	goto L21
L20:
	;
	goto L21
L21:
	;
	if v19 != 0 {
		goto L22
	} else {
		goto L23
	}
L22:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v19)), 0, 4))) = v31 + int32(12)
	goto L24
L23:
	;
	goto L24
L24:
	;
	if v21 != 0 {
		goto L25
	} else {
		goto L26
	}
L25:
	;
	v61 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 0, 4))) = v61
	goto L27
L26:
	;
	goto L27
L27:
	;
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 172, 4)))
	v69 = v63
	goto L8
L28:
	;
	v81 = v76
	goto L31
L29:
	;
	goto L30
L30:
	;
	v230 = F_wolfSSL_BIO_write(m, l0, int32(8953159), int32(1))
	mBase = m.M
	v231 = m.ExcPending
	if v231 != 0 {
		goto L49
	} else {
		goto L78
	}
L31:
	;
	v83 = int32(0)
	v84 = v83 - v81
	if v83 < v84 {
		goto L34
	} else {
		goto L35
	}
L32:
	;
	goto L30
L33:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 0, 4))) = v81
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 4, 4))) = v137
	v140 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 188, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 8, 4))) = v140
	v142 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 180, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 12, 4))) = v142
	v148 = F_snprintf(m, v7+int32(16), int32(160), int32(8939229), v7)
	mBase = m.M
	v149 = m.ExcPending
	if v149 != 0 {
		goto L49
	} else {
		goto L50
	}
L34:
	;
	v89 = v84 - int32(3)
	if base.Ui32(int32(62)) <= base.Ui32(v89) {
		goto L37
	} else {
		goto L38
	}
L35:
	;
	v107 = v84
	goto L36
L36:
	;
	if base.B2i32(base.Ui32(int32(999)) < base.Ui32(v107+int32(1999)))&base.B2i32(base.Ui32(int32(204)) <= base.Ui32(v107+int32(300))) == int32(0) {
		goto L40
	} else {
		goto L41
	}
L37:
	;
	v107 = int32(0) - v84
	goto L36
L38:
	;
	if base.I32_wrap_i64(int64(base.Ui64(int64(2882303761626074817))>>(uint(base.I64_extend_i32_u(v89))%64)))&int32(1) == int32(0) {
		goto L37
	} else {
		goto L39
	}
L39:
	;
	v104 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v89<<(uint(int32(2))%32)+int32(18524084))), 0, 4)))
	v137 = v104
	goto L33
L40:
	;
	v120 = F_wc_GetErrorString(m, v107)
	mBase = m.M
	v137 = v120
	goto L33
L41:
	;
	goto L42
L42:
	;
	if v107 == int32(0) {
		goto L43
	} else {
		goto L44
	}
L43:
	;
	v137 = int32(8579771)
	goto L33
L44:
	;
	goto L45
L45:
	;
	if base.Ui32(v107) <= base.Ui32(int32(-518)) {
		goto L46
	} else {
		goto L47
	}
L46:
	;
	v137 = int32(8535001)
	goto L33
L47:
	;
	goto L48
L48:
	;
	v134 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v107<<(uint(int32(2))%32)+int32(18526400))), 0, 4)))
	v137 = v134
	goto L33
L49:
	;
	return
L50:
	;
	v151 = v7 + int32(16)
	v154 = F_strlen(m, v151)
	mBase = m.M
	v155 = F_wolfSSL_BIO_write(m, l0, v151, v154)
	mBase = m.M
	v156 = m.ExcPending
	if v156 != 0 {
		goto L49
	} else {
		goto L51
	}
L51:
	;
	F_wc_RemoveErrorNode(m, int32(0))
	mBase = m.M
	v159 = m.ExcPending
	if v159 != 0 {
		goto L49
	} else {
		goto L52
	}
L52:
	;
	v162 = v7 + int32(188)
	v164 = v7 + int32(184)
	v166 = v7 + int32(180)
	v170 = F_wc_LockMutex(m, int32(18998096))
	mBase = m.M
	if v170 == int32(0) {
		goto L54
	} else {
		goto L55
	}
L53:
	;
	if int32(0) <= v221 {
		v81 = v221
		goto L31
	} else {
		goto L77
	}
L54:
	;
	goto L59
L55:
	;
	v221 = int32(-106)
	goto L56
L56:
	;
	goto L53
L57:
	;
	v216 = F_wc_UnLockMutex(m, int32(18998096))
	mBase = m.M
	v221 = v214
	goto L56
L58:
	;
	if v176 == int32(0) {
		v214 = int32(-192)
		goto L57
	} else {
		goto L67
	}
L59:
	;
	v176 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18998084, 0, 4)))
	goto L58
L67:
	;
	if v162 != 0 {
		goto L68
	} else {
		goto L69
	}
L68:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v162)), 0, 4))) = v176 + int32(92)
	goto L70
L69:
	;
	goto L70
L70:
	;
	if v164 != 0 {
		goto L71
	} else {
		goto L72
	}
L71:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v164)), 0, 4))) = v176 + int32(12)
	goto L73
L72:
	;
	goto L73
L73:
	;
	if v166 != 0 {
		goto L74
	} else {
		goto L75
	}
L74:
	;
	v206 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 176, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v166)), 0, 4))) = v206
	goto L76
L75:
	;
	goto L76
L76:
	;
	v208 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v176)), 172, 4)))
	v214 = v208
	goto L57
L77:
	;
	goto L32
L78:
	;
	goto L3
}
func F_wolfSSL_ERR_print_errors_cb(m *base.Module, l0 int32, l1 int32) {
	var v4 int32
	_ = v4
	F_wc_ERR_print_errors_cb(m, l0, l1)
	v4 = m.ExcPending
	if v4 != 0 {
		return
	} else {
		return
	}
}

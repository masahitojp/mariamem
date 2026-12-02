package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_OPENSSL_hexstr2buf(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	var v27 int32
	_ = v27
	var v28 int32
	_ = v28
	var v32 int32
	_ = v32
	var v33 int32
	_ = v33
	var v37 int32
	_ = v37
	var v40 int32
	_ = v40
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v66 int32
	_ = v66
	var v68 int32
	_ = v68
	var v90 int32
	_ = v90
	var v91 int32
	_ = v91
	var v98 int32
	_ = v98
	var v104 int32
	_ = v104
	var v107 int32
	_ = v107
	var v109 int32
	_ = v109
	var v115 int32
	_ = v115
	v3 = int32(0)
	v10 = F_strlen(m, l0)
	mBase = m.M
	v13 = F_wolfSSL_Malloc(m, int32(base.Ui32(v10)>>(uint(int32(1))%32)))
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	if v13 == int32(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	if v10 == int32(0) {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	if l1 != 0 {
		goto L37
	} else {
		goto L38
	}
L7:
	;
	v115 = v3
	goto L6
L8:
	;
	goto L9
L9:
	;
	v27 = v3
	v28 = v3
	goto L10
L10:
	;
	v32 = l0 + v28
	v33 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32)), 0, 1))))
	if v33 == int32(58) {
		goto L12
	} else {
		goto L13
	}
L11:
	;
	v115 = v107
	goto L6
L12:
	;
	v37 = v28 + int32(1)
	if base.Ui32(v37) < base.Ui32(v10) {
		v28 = v37
		goto L10
	} else {
		goto L15
	}
L13:
	;
	goto L14
L14:
	;
	v40 = v33 - int32(48)
	if base.Ui32(v40&int32(255)) < base.Ui32(int32(10)) {
		v63 = v40
		goto L16
	} else {
		goto L17
	}
L15:
	;
	v115 = v27
	goto L6
L16:
	;
	v66 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v32+int32(1))), 0, 1))))
	v68 = v66 - int32(48)
	if base.Ui32(v68&int32(255)) < base.Ui32(int32(10)) {
		v91 = v68
		goto L24
	} else {
		goto L25
	}
L17:
	;
	if base.Ui32((v33-int32(65))&int32(255)) <= base.Ui32(int32(5)) {
		goto L18
	} else {
		goto L19
	}
L18:
	;
	v63 = v33 - int32(55)
	goto L16
L19:
	;
	goto L20
L20:
	;
	if base.Ui32(int32(6)) <= base.Ui32((v33-int32(97))&int32(255)) {
		goto L21
	} else {
		goto L22
	}
L21:
	;
	v62 = int32(-1)
	goto L23
L22:
	;
	v62 = v33 - int32(87)
	goto L23
L23:
	;
	v63 = v62
	goto L16
L24:
	;
	if base.I32_extend8_s(v63)|base.I32_extend8_s(v91) < int32(0) {
		goto L32
	} else {
		goto L33
	}
L25:
	;
	if base.Ui32((v66-int32(65))&int32(255)) <= base.Ui32(int32(5)) {
		goto L26
	} else {
		goto L27
	}
L26:
	;
	v91 = v66 - int32(55)
	goto L24
L27:
	;
	goto L28
L28:
	;
	if base.Ui32(int32(6)) <= base.Ui32((v66-int32(97))&int32(255)) {
		goto L29
	} else {
		goto L30
	}
L29:
	;
	v90 = int32(-1)
	goto L31
L30:
	;
	v90 = v66 - int32(87)
	goto L31
L31:
	;
	v91 = v90
	goto L24
L32:
	;
	F_wolfSSL_Free(m, v13)
	mBase = m.M
	v98 = m.ExcPending
	if v98 != 0 {
		goto L1
	} else {
		goto L35
	}
L33:
	;
	goto L34
L34:
	;
	v104 = v91 | v63<<(uint(int32(4))%32)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v27+v13)), 0, 1))) = uint8(v104)
	v107 = v27 + int32(1)
	v109 = v28 + int32(2)
	if base.Ui32(v109) < base.Ui32(v10) {
		v27 = v107
		v28 = v109
		goto L10
	} else {
		goto L36
	}
L35:
	;
	return int32(0)
L36:
	;
	goto L11
L37:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4))) = v115
	goto L39
L38:
	;
	goto L39
L39:
	;
	return v13
}
func F_wolfSSL_OpenSSL_add_all_algorithms_noconf(m *base.Module) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18995708, 0, 4)))
	if v3 == int32(0) {
		v7 = F_wolfSSL_Init(m)
		mBase = m.M
		v10 = m.ExcPending
		if v10 != 0 {
			return int32(0)
		} else {
			if v7 != int32(1) {
				v15 = int32(-1)
			} else {
				v15 = int32(1)
			}
			return v15
		}
	} else {
		v15 = int32(1)
		return v15
	}
}

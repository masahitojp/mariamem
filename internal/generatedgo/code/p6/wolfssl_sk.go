package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_wolfSSL_sk_SSL_CIPHER_find(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v10 int32
	_ = v10
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	v3 = int32(0)
	if l0 == v3 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(-1)
L2:
	;
	if l1 == int32(0) {
		goto L1
	} else {
		goto L3
	}
L3:
	;
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v10 <= int32(0) {
		goto L1
	} else {
		goto L4
	}
L4:
	;
	v13 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v14 = l0
	v16 = v3
	goto L5
L5:
	;
	v19 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 4, 1))))
	if v19 != v13 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L1
L7:
	;
	v27 = v16 + int32(1)
	if v10 <= v27 {
		goto L1
	} else {
		goto L10
	}
L8:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 5, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 1, 1))))
	if v21 != v22 {
		goto L7
	} else {
		goto L9
	}
L9:
	;
	return v10 - v16
L10:
	;
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 16, 4)))
	if v29 != 0 {
		v14 = v29
		v16 = v27
		goto L5
	} else {
		goto L11
	}
L11:
	;
	goto L6
}
func F_wolfSSL_sk_new_node(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v7 int32
	_ = v7
	var v8, v8__h uint64
	_, _ = v8, v8__h
	v4 = F_wolfSSL_Malloc(m, int32(24))
	mBase = m.M
	v7 = m.ExcPending
	if v7 != 0 {
		return int32(0)
	} else {
		if v4 != 0 {
			v8, v8__h = 0x0, 0x0
			base.Simd_p_v128_store(m, v4, int32(0), v8, v8__h)
			*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 16, 8))) = int64(0)
			*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 12, 4))) = l0
		} else {
		}
		return v4
	}
}

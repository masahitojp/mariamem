package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_my_well_formed_char_length_gbk(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v13 int32
	_ = v13
	var v18 int32
	_ = v18
	var v20 int32
	_ = v20
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v55 int32
	_ = v55
	var v60 int32
	_ = v60
	if base.Ui32(l2) <= base.Ui32(l1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v60
	return l3 - v55
L2:
	;
	v55 = l3
	v60 = l1
	goto L1
L3:
	;
	if l3 == int32(0) {
		goto L2
	} else {
		goto L4
	}
L4:
	;
	v13 = l1
	v18 = l3
	goto L5
L5:
	;
	v20 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 1))))
	if int32(0) <= v20 {
		goto L8
	} else {
		goto L9
	}
L6:
	;
	v55 = v51
	v60 = v49
	goto L1
L7:
	;
	v51 = v18 - int32(1)
	if base.Ui32(l2) <= base.Ui32(v49) {
		v55 = v51
		v60 = v49
		goto L1
	} else {
		goto L17
	}
L8:
	;
	v49 = v13 + int32(1)
	goto L7
L9:
	;
	goto L10
L10:
	;
	v26 = v13 + int32(2)
	if base.Ui32(l2) < base.Ui32(v26) {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v13
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = v13
	return l3 - v18
L12:
	;
	v29 = v20 & int32(255)
	if v29 == int32(128) {
		goto L11
	} else {
		goto L13
	}
L13:
	;
	if v29 == int32(255) {
		goto L11
	} else {
		goto L14
	}
L14:
	;
	v34 = int32(*(*int8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 1, 1))))
	if v34 < int32(-1) {
		v49 = v26
		goto L7
	} else {
		goto L15
	}
L15:
	;
	if base.Ui32(int32(192)) < base.Ui32((v34-int32(127))&int32(255)) {
		v49 = v26
		goto L7
	} else {
		goto L16
	}
L16:
	;
	goto L11
L17:
	;
	if v18 != int32(1) {
		v13 = v49
		v18 = v51
		goto L5
	} else {
		goto L18
	}
L18:
	;
	goto L6
}
func F_my_well_formed_char_length_ucs2(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v19 int32
	_ = v19
	var v20 int32
	_ = v20
	v8 = l3 << (uint(int32(1)) % 32)
	v9 = l2 - l1
	if base.Ui32(v8) <= base.Ui32(v9) {
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = int32(0)
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = l1 + v8
		return l3
	} else {
		v16 = int32(1)
		v17 = l2 - v16
		v19 = v9 & v16
		if v19 != 0 {
			v20 = v17
		} else {
			v20 = l2
		}
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 0, 4))) = v20
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 4, 4))) = (int32(0) - v19) & v17
		return int32(base.Ui32(v9) >> (uint(int32(1)) % 32))
	}
}

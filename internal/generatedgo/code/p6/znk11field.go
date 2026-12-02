package p6

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK11Field_float3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 float32
	_ = v7
	var v8 float32
	_ = v8
	var v11 int32
	_ = v11
	v7 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*float32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	if base.F32_lt(v7, v8) != 0 {
		v11 = int32(-1)
	} else {
		v11 = base.F32_gt(v7, v8)
	}
	return v11
}
func F__ZNK11Field_short17get_max_int_valueEv(m *base.Module, l0 int32) int64 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int64
	_ = v5
	v4 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 139, 1))))
	if v4 != 0 {
		v5 = int64(65535)
	} else {
		v5 = int64(32767)
	}
	return v5
}
func F__ZNK11Field_timef3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	var v22 int32
	_ = v22
	var v23 int32
	_ = v23
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v35 int32
	_ = v35
	v4 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 140, 2))))
	v5 = int32(1)
	v10 = int32(base.Ui32(v4+v5)>>(uint(v5)%32)) + int32(3)
	goto L1
L1:
	;
	v11 = int32(0)
	if v10 == v11 {
		v35 = v11
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v35
L3:
	;
	goto L2
L4:
	;
	v16 = l1
	v17 = l2
	v18 = v10
	goto L5
L5:
	;
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	v23 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 1))))
	if v22 == v23 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	v35 = v22 - v23
	goto L3
L7:
	;
	v25 = int32(1)
	v30 = v18 - v25
	if v30 != 0 {
		v16 = v16 + v25
		v17 = v17 + v25
		v18 = v30
		goto L5
	} else {
		goto L10
	}
L8:
	;
	goto L9
L9:
	;
	goto L6
L10:
	;
	v35 = v11
	goto L3
}

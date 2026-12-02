package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_bitmap_get_first_set(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v13 int64
	_ = v13
	var v23 int32
	_ = v23
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v5) <= base.Ui32(v6) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v9 = int32(0)
	v10 = v5
	goto L4
L2:
	;
	goto L3
L3:
	;
	return int32(-1)
L4:
	;
	v13 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	if v13 != int64(0) {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	goto L3
L6:
	;
	return base.I32_wrap_i64(base.I64_ctz(v13)) + v9
L7:
	;
	goto L8
L8:
	;
	v23 = v10 + int32(8)
	if base.Ui32(v23) <= base.Ui32(v6) {
		v9 = v9 - int32(-64)
		v10 = v23
		goto L4
	} else {
		goto L9
	}
L9:
	;
	goto L5
}
func F_bitmap_get_next_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v17 int32
	_ = v17
	var v18 int64
	_ = v18
	var v22 int64
	_ = v22
	var v25 int32
	_ = v25
	var v28 int32
	_ = v28
	var v29 int32
	_ = v29
	var v36 int32
	_ = v36
	var v37 int64
	_ = v37
	var v64 int32
	_ = v64
	v7 = int32(-1)
	v9 = l1 + int32(1)
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	if base.Ui32(v10) <= base.Ui32(v9) {
		v64 = v7
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return v64
L2:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v17 = v12 + int32(base.Ui32(v9)>>(uint(int32(6))%32))<<(uint(int32(3))%32)
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 0, 8)))
	v22 = v18 & (int64(-1) << (uint(base.I64_extend_i32_u(v9)) % 64))
	if v22 == int64(0) {
		goto L3
	} else {
		goto L4
	}
L3:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v28 = v17 + int32(8)
	v29 = v9
	goto L6
L4:
	;
	goto L5
L5:
	;
	if base.I32_wrap_i64(int64(base.Ui64(v22)>>(uint(base.I64_extend_i32_u(v9&int32(63)))%64)))&int32(1) != 0 {
		goto L10
	} else {
		goto L11
	}
L6:
	;
	if base.Ui32(v25) < base.Ui32(v28) {
		v64 = v7
		goto L1
	} else {
		goto L8
	}
L7:
	;
	return base.I32_wrap_i64(base.I64_ctz(v37)) | v36&int32(-64)
L8:
	;
	v36 = v29 - int32(-64)
	v37 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v28)), 0, 8)))
	if v37 == int64(0) {
		v28 = v28 + int32(8)
		v29 = v36
		goto L6
	} else {
		goto L9
	}
L9:
	;
	goto L7
L10:
	;
	return v9
L11:
	;
	goto L12
L12:
	;
	v64 = base.I32_wrap_i64(base.I64_ctz(v22)) | v9&int32(-64)
	goto L1
}
func F_bitmap_get_prev_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v7 int32
	_ = v7
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v20 int64
	_ = v20
	var v27 int32
	_ = v27
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 16, 4)))
	v7 = l1
	goto L1
L1:
	;
	v12 = v7 - int32(1)
	if base.Ui32(v5) <= base.Ui32(v12) {
		v27 = int32(-1)
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return v27
L3:
	;
	goto L2
L4:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v20 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14+int32(base.Ui32(v12)>>(uint(int32(3))%32))&int32(536870904))), 0, 8)))
	if int64(base.Ui64(v20)>>(uint(base.I64_extend_i32_u(v12))%64))&int64(1) == int64(0) {
		v7 = v12
		goto L1
	} else {
		goto L5
	}
L5:
	;
	v27 = v12
	goto L3
}

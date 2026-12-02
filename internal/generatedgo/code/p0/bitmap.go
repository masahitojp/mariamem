package p0

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F_bitmap_bits_set(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int64
	_ = v12
	var v20 int32
	_ = v20
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	v2 = int32(0)
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	if base.Ui32(v5) <= base.Ui32(v6) {
		v9 = v2
		v10 = v5
		for {
			v12 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
			v20 = base.I32_popcnt(base.I32_wrap_i64(v12)) + v9 + base.I32_popcnt(base.I32_wrap_i64(int64(base.Ui64(v12)>>(uint(int64(32))%64))))
			v22 = v10 + int32(8)
			if base.Ui32(v22) <= base.Ui32(v6) {
				v9 = v20
				v10 = v22
				continue
			} else {
				break
			}
			break
		}
		v25 = v20
	} else {
		v25 = v2
	}
	return v25
}
func F_bitmap_fast_test_and_set(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v10 int32
	_ = v10
	var v11 int64
	_ = v11
	var v13 int64
	_ = v13
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v10 = v5 + int32(base.Ui32(l1)>>(uint(int32(3))%32))&int32(536870904)
	v11 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	v13 = base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8))) = v11 | int64(1)<<(uint(v13)%64)
	return base.I32_wrap_i64(int64(base.Ui64(v11)>>(uint(v13)%64))) & int32(1)
}
func F_bitmap_is_overlapping(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v6 int32
	_ = v6
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v17 int64
	_ = v17
	var v18 int64
	_ = v18
	var v19 int32
	_ = v19
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = v8
	v10 = v7
	goto L1
L1:
	;
	if base.Ui32(v6) < base.Ui32(v9) {
		goto L3
	} else {
		goto L4
	}
L2:
	;
	return int32(1)
L3:
	;
	return int32(0)
L4:
	;
	goto L5
L5:
	;
	v17 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 8)))
	v18 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v10)), 0, 8)))
	v19 = int32(8)
	if v17&v18 == int64(0) {
		v9 = v9 + v19
		v10 = v10 + v19
		goto L1
	} else {
		goto L6
	}
L6:
	;
	goto L2
}

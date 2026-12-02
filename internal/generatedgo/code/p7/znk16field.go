package p7

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK16Field_time_hires7size_ofEv(m *base.Module, l0 int32) int32 {
	return int32(152)
}
func F__ZNK16Field_timestamp03cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	return base.B2i32(base.Ui32(v5) < base.Ui32(v4)) - base.B2i32(base.Ui32(v4) < base.Ui32(v5))
}
func F__ZNK16Field_timestamp07size_ofEv(m *base.Module, l0 int32) int32 {
	return int32(136)
}
func F__ZNK16Field_timestampf11binlog_typeEv(m *base.Module, l0 int32) int32 {
	return int32(17)
}
func F__ZNK16Field_timestampf3cmpEPKhS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int32
	_ = v24
	var v29 int32
	_ = v29
	var v34 int32
	_ = v34
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v4)), 152, 4)))
	v6 = m.T0[v5].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v9 = m.ExcPending
	if v9 != 0 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	v10 = int32(0)
	if v6 == v10 {
		v34 = v10
		goto L4
	} else {
		goto L5
	}
L3:
	;
	return v34
L4:
	;
	goto L3
L5:
	;
	v15 = l1
	v16 = l2
	v17 = v6
	goto L6
L6:
	;
	v21 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 0, 1))))
	v22 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v16)), 0, 1))))
	if v21 == v22 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v34 = v21 - v22
	goto L4
L8:
	;
	v24 = int32(1)
	v29 = v17 - v24
	if v29 != 0 {
		v15 = v15 + v24
		v16 = v16 + v24
		v17 = v29
		goto L6
	} else {
		goto L11
	}
L9:
	;
	goto L10
L10:
	;
	goto L7
L11:
	;
	v34 = v10
	goto L4
}

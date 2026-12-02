package p3

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZNK15Field_varstring10cmp_binaryEPKhS1_j(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v15 int32
	_ = v15
	var v16 int32
	_ = v16
	var v19 int32
	_ = v19
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v32 int32
	_ = v32
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v39 int32
	_ = v39
	var v44 int32
	_ = v44
	var v49 int32
	_ = v49
	var v52 int32
	_ = v52
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
	if v8 == int32(1) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	if base.Ui32(v15) < base.Ui32(l3) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v11 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 1))))
	v12 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 1))))
	v15 = v11
	v16 = v12
	goto L1
L3:
	;
	goto L4
L4:
	;
	v13 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 2))))
	v14 = int32(*(*uint16)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 2))))
	v15 = v13
	v16 = v14
	goto L1
L5:
	;
	v19 = v15
	goto L7
L6:
	;
	v19 = l3
	goto L7
L7:
	;
	if base.Ui32(v16) < base.Ui32(l3) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v21 = v16
	goto L10
L9:
	;
	v21 = l3
	goto L10
L10:
	;
	if v19 == v21 {
		goto L11
	} else {
		goto L12
	}
L11:
	;
	v25 = int32(0)
	if v19 == v25 {
		v49 = v25
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v52 = int32(1)
	goto L13
L13:
	;
	return v52
L14:
	;
	v52 = v49
	goto L13
L15:
	;
	goto L14
L16:
	;
	v30 = l1 + v8
	v31 = l2 + v8
	v32 = v19
	goto L17
L17:
	;
	v36 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30)), 0, 1))))
	v37 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 1))))
	if v36 == v37 {
		goto L19
	} else {
		goto L20
	}
L18:
	;
	v49 = v36 - v37
	goto L15
L19:
	;
	v39 = int32(1)
	v44 = v32 - v39
	if v44 != 0 {
		v30 = v30 + v39
		v31 = v31 + v39
		v32 = v44
		goto L17
	} else {
		goto L22
	}
L20:
	;
	goto L21
L21:
	;
	goto L18
L22:
	;
	v49 = v25
	goto L15
}
func F__ZNK15Field_varstring11sort_lengthEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v2 int32
	_ = v2
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	v2 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 92, 4)))
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 180, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		return v2 + v5
	}
}
func F__ZNK15Field_varstring22tmp_engine_column_typeEb(m *base.Module, l0 int32, l1 int32) int32 {
	return int32(8)
}
func F__ZNK15Field_varstring27update_data_type_statisticsEP20Data_type_statistics(m *base.Module, l0 int32, l1 int32) {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v7 int32
	_ = v7
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v11 int32
	_ = v11
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 16, 4))) = v3 + int32(1)
	v7 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 152, 4)))
	v9 = m.T0[v8].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v10 = m.ExcPending
	if v10 != 0 {
		return
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4)))
		*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 12, 4))) = v9 + v11
		return
	}
}
func F__ZNK15Field_varstring8key_typeEv(m *base.Module, l0 int32) int32 {
	mBase := m.M
	_ = mBase
	var v3 int32
	_ = v3
	var v4 int32
	_ = v4
	var v5 int32
	_ = v5
	var v8 int32
	_ = v8
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v18 int32
	_ = v18
	v3 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v4 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v3)), 208, 4)))
	v5 = m.T0[v4].(func(*base.Module, int32) int32)(m, l0)
	mBase = m.M
	v8 = m.ExcPending
	if v8 != 0 {
		return int32(0)
	} else {
		v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 148, 4)))
		v13 = base.B2i32(v11 == int32(1))
		if v11 == int32(1) {
			v14 = int32(16)
		} else {
			v14 = int32(18)
		}
		if v11 == int32(1) {
			v17 = int32(15)
		} else {
			v17 = int32(17)
		}
		if v5 != 0 {
			v18 = v14
		} else {
			v18 = v17
		}
		return v18
	}
}

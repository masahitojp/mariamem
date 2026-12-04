package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z8err_convPcjPKcjPK15charset_info_st(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v14 int32
	_ = v14
	var v19 int32
	_ = v19
	var v24 int32
	_ = v24
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v38 int32
	_ = v38
	var v46 int32
	_ = v46
	var v56 int32
	_ = v56
	var v59 int32
	_ = v59
	var v63 int32
	_ = v63
	var v64 int32
	_ = v64
	var v66 int32
	_ = v66
	var v69 int32
	_ = v69
	var v71 int32
	_ = v71
	var v72 int32
	_ = v72
	var v75 int32
	_ = v75
	var v77 int32
	_ = v77
	var v78 int32
	_ = v78
	var v81 int32
	_ = v81
	var v82 int32
	_ = v82
	var v84 int32
	_ = v84
	var v90 int32
	_ = v90
	v9 = m.G0
	v11 = v9 - int32(16)
	m.G0 = v11
	v14 = l1 - int32(1)
	if l4 == int32(18521900) {
		goto L2
	} else {
		goto L3
	}
L1:
	;
	m.G0 = v11 + int32(16)
	return v90
L2:
	;
	if l3 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L3:
	;
	goto L4
L4:
	;
	v75 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 27406104, 0, 4)))
	v77 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l4)), 104, 4)))
	v78 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v77)), 20, 4)))
	v81 = F_my_convert_using_func(m, l0, v14, v75, int32(10838), l2, l3, l4, v78, v11+int32(12))
	mBase = m.M
	v82 = m.ExcPending
	if v82 != 0 {
		goto L19
	} else {
		goto L23
	}
L5:
	;
	v19 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v19)
	v90 = v19
	goto L1
L6:
	;
	goto L7
L7:
	;
	if v14 == int32(0) {
		goto L8
	} else {
		goto L9
	}
L8:
	;
	v24 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 1))) = uint8(v24)
	v90 = v24
	goto L1
L9:
	;
	goto L10
L10:
	;
	v27 = int32(0)
	v29 = l0
	v30 = v27
	v33 = v27
	goto L11
L11:
	;
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v30+l2)), 0, 1))))
	if base.Ui32((v38-int32(32))&int32(255)) <= base.Ui32(int32(94)) {
		goto L15
	} else {
		goto L16
	}
L12:
	;
	v72 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v69)), 0, 1))) = uint8(v72)
	v90 = v71
	goto L1
L13:
	;
	goto L12
L14:
	;
	v66 = v30 + int32(1)
	if base.Ui32(l3) <= base.Ui32(v66) {
		v69 = v64
		v71 = v63
		goto L13
	} else {
		goto L21
	}
L15:
	;
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 0, 1))) = uint8(v38)
	v46 = int32(1)
	v63 = v33 + v46
	v64 = v29 + v46
	goto L14
L16:
	;
	goto L17
L17:
	;
	if base.Ui32(v14) <= base.Ui32(v33+int32(4)) {
		v69 = v29
		v71 = v33
		goto L13
	} else {
		goto L18
	}
L18:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v38
	v56 = F_my_snprintf(m, v29, int32(5), int32(8721659), v11)
	mBase = m.M
	v59 = m.ExcPending
	if v59 != 0 {
		goto L19
	} else {
		goto L20
	}
L19:
	;
	return int32(0)
L20:
	;
	v63 = v56 + v33
	v64 = v29 + int32(4)
	goto L14
L21:
	;
	if base.Ui32(v63) < base.Ui32(v14) {
		v29 = v64
		v30 = v66
		v33 = v63
		goto L11
	} else {
		goto L22
	}
L22:
	;
	v69 = v64
	v71 = v63
	goto L13
L23:
	;
	v84 = int32(0)
	*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0+v81)), 0, 1))) = uint8(v84)
	v90 = v81
	goto L1
}
func F__Z8rbt_nextPK8ib_rbt_tPK13ib_rbt_node_t(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v10 int32
	_ = v10
	var v12 int32
	_ = v12
	var v14 int32
	_ = v14
	var v17 int32
	_ = v17
	var v21 int32
	_ = v21
	var v25 int32
	_ = v25
	var v27 int32
	_ = v27
	var v29 int32
	_ = v29
	if l1 == int32(0) {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	return int32(0)
L2:
	;
	goto L3
L3:
	;
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 8, 4)))
	v10 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	if v9 == v10 {
		goto L5
	} else {
		goto L6
	}
L4:
	;
	return v29
L5:
	;
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v14 = l1
	goto L8
L6:
	;
	goto L7
L7:
	;
	v25 = v9
	goto L14
L8:
	;
	v17 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v14)), 12, 4)))
	if v12 == v17 {
		goto L10
	} else {
		goto L11
	}
L9:
	;
	v29 = v17
	goto L4
L10:
	;
	return int32(0)
L11:
	;
	goto L12
L12:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v17)), 8, 4)))
	if v14 == v21 {
		v14 = v17
		goto L8
	} else {
		goto L13
	}
L13:
	;
	goto L9
L14:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v27 != v10 {
		v25 = v27
		goto L14
	} else {
		goto L16
	}
L15:
	;
	v29 = v25
	goto L4
L16:
	;
	goto L15
}
func F__Z8sortcmp2PvPKvS1_(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v11 int32
	_ = v11
	var v12 int32
	_ = v12
	var v13 int32
	_ = v13
	var v16 int32
	_ = v16
	if l1 != 0 {
		v7 = l1 + int32(4)
	} else {
		v7 = int32(0)
	}
	if l2 != 0 {
		v11 = l2 + int32(4)
	} else {
		v11 = int32(0)
	}
	v12 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v13 = F__Z7sortcmpPK13Binary_stringS1_PK15charset_info_st(m, v7, v11, v12)
	mBase = m.M
	v16 = m.ExcPending
	if v16 != 0 {
		return int32(0)
	} else {
		return v13
	}
}

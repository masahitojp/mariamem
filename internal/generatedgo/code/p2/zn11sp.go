package p2

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN11sp_pcontext15find_goto_labelEPK25st_mysql_const_lex_stringb(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v18 int32
	_ = v18
	var v21 int32
	_ = v21
	var v22 int32
	_ = v22
	var v24 int64
	_ = v24
	var v26 int64
	_ = v26
	var v29 int64
	_ = v29
	var v36 int32
	_ = v36
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v41 int32
	_ = v41
	var v46 int32
	_ = v46
	var v47 int32
	_ = v47
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	v7 = l0
	v9 = l2
	goto L1
L1:
	;
	v18 = v7 + int32(212)
	goto L4
L2:
	;
	return v22
L3:
	;
	goto L2
L4:
	;
	v21 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v18)), 0, 4)))
	v22 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v21)), 4, 4)))
	if v22 != 0 {
		goto L6
	} else {
		goto L7
	}
L5:
	;
	if v9&int32(1) == int32(0) {
		goto L3
	} else {
		goto L12
	}
L6:
	;
	v24 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 8)))
	v26 = int64(32)
	v29 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 8)))
	v36 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v37 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v36)), 4, 4)))
	v38 = m.T0[v37].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v24), base.I32_wrap_i64(int64(base.Ui64(v24)>>(uint(v26)%64))), base.I32_wrap_i64(v29), base.I32_wrap_i64(int64(base.Ui64(v29)>>(uint(v26)%64))), int32(0))
	mBase = m.M
	v41 = m.ExcPending
	if v41 != 0 {
		goto L9
	} else {
		goto L10
	}
L7:
	;
	goto L8
L8:
	;
	goto L5
L9:
	;
	return int32(0)
L10:
	;
	if v38 != 0 {
		v18 = v21
		goto L4
	} else {
		goto L11
	}
L11:
	;
	goto L3
L12:
	;
	v46 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 252, 4)))
	v47 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v7)), 36, 4)))
	if v46 == int32(1) {
		goto L14
	} else {
		goto L15
	}
L13:
	;
	if v53 != 0 {
		v7 = v53
		v9 = int32(1)
		goto L1
	} else {
		goto L19
	}
L14:
	;
	if v47 == int32(0) {
		goto L3
	} else {
		goto L17
	}
L15:
	;
	goto L16
L16:
	;
	if v46 != 0 {
		goto L3
	} else {
		goto L18
	}
L17:
	;
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 36, 4)))
	v53 = v52
	goto L13
L18:
	;
	v53 = v47
	goto L13
L19:
	;
	goto L3
}
func F__ZN11sp_variable14find_row_fieldEPK25st_mysql_const_lex_stringS2_Pj(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v13 int32
	_ = v13
	var v14 int32
	_ = v14
	var v16 int32
	_ = v16
	var v18 int32
	_ = v18
	var v26 int32
	_ = v26
	var v29 int32
	_ = v29
	var v30 int32
	_ = v30
	var v31 int32
	_ = v31
	var v35 int32
	_ = v35
	var v40 int64
	_ = v40
	var v42 int64
	_ = v42
	var v45 int64
	_ = v45
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	var v55 int32
	_ = v55
	var v58 int32
	_ = v58
	var v62 int32
	_ = v62
	var v63 int32
	_ = v63
	var v72 int32
	_ = v72
	var v73 int32
	_ = v73
	var v81 int32
	_ = v81
	var v87 int32
	_ = v87
	v9 = m.G0
	v11 = v9 - int32(32)
	m.G0 = v11
	v13 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 156, 4)))
	if v13 != 0 {
		goto L3
	} else {
		goto L4
	}
L1:
	;
	m.G0 = v11 + int32(32)
	return v87
L2:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = int32(0)
	v29 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v13)), 0, 4)))
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v29)), 4, 4)))
	if v30 != 0 {
		goto L9
	} else {
		goto L10
	}
L3:
	;
	v14 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 24, 4)))
	v16 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 16992796, 0, 4)))
	if v14 == v16 {
		goto L2
	} else {
		goto L6
	}
L4:
	;
	goto L5
L5:
	;
	v18 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 0, 4))) = v18
	F_my_printf_error(m, int32(1105), int32(8648362), int32(0), v11)
	mBase = m.M
	v26 = m.ExcPending
	if v26 != 0 {
		goto L7
	} else {
		goto L8
	}
L6:
	;
	goto L5
L7:
	;
	return int32(0)
L8:
	;
	v87 = int32(0)
	goto L1
L9:
	;
	v31 = v29
	v35 = v30
	goto L12
L10:
	;
	goto L11
L11:
	;
	v72 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	v73 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 20, 4))) = v73
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v11)), 16, 4))) = v72
	F_my_error(m, int32(4082), int32(0), v11+int32(16))
	mBase = m.M
	v81 = m.ExcPending
	if v81 != 0 {
		goto L7
	} else {
		goto L17
	}
L12:
	;
	v40 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v35)), 40, 8)))
	v42 = int64(32)
	v45 = *(*int64)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l2)), 0, 8)))
	v52 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, 18483244, 0, 4)))
	v53 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v52)), 4, 4)))
	v54 = m.T0[v53].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, int32(18483136), base.I32_wrap_i64(v40), base.I32_wrap_i64(int64(base.Ui64(v40)>>(uint(v42)%64))), base.I32_wrap_i64(v45), base.I32_wrap_i64(int64(base.Ui64(v45)>>(uint(v42)%64))), int32(0))
	mBase = m.M
	v55 = m.ExcPending
	if v55 != 0 {
		goto L7
	} else {
		goto L14
	}
L13:
	;
	goto L11
L14:
	;
	if v54 == int32(0) {
		v87 = v35
		goto L1
	} else {
		goto L15
	}
L15:
	;
	v58 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4)))
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l3)), 0, 4))) = v58 + int32(1)
	v62 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v31)), 0, 4)))
	v63 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v62)), 4, 4)))
	if v63 != 0 {
		v31 = v62
		v35 = v63
		goto L12
	} else {
		goto L16
	}
L16:
	;
	goto L13
L17:
	;
	v87 = int32(0)
	goto L1
}

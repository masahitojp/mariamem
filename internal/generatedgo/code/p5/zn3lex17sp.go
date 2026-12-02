package p5

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__ZN3LEX17sp_exit_statementEP3THDP4ItemRK25st_mysql_const_lex_string(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	mBase := m.M
	_ = mBase
	var v7 int32
	_ = v7
	var v9 int32
	_ = v9
	var v11 int32
	_ = v11
	var v15 int32
	_ = v15
	var v22 int32
	_ = v22
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v27 int32
	_ = v27
	var v30 int32
	_ = v30
	var v33 int32
	_ = v33
	var v50 int32
	_ = v50
	var v52 int32
	_ = v52
	var v53 int32
	_ = v53
	var v54 int32
	_ = v54
	v7 = m.G0
	v9 = v7 - int32(16)
	m.G0 = v9
	v11 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4444, 4)))
	v15 = v11
	goto L3
L1:
	;
	m.G0 = v9 + int32(16)
	return v54
L2:
	;
	if v26 == int32(0) {
		goto L14
	} else {
		goto L15
	}
L3:
	;
	v22 = v15 + int32(200)
	goto L6
L4:
	;
	goto L2
L5:
	;
	goto L4
L6:
	;
	v25 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v22)), 0, 4)))
	v26 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v25)), 4, 4)))
	if v26 != 0 {
		goto L8
	} else {
		goto L9
	}
L7:
	;
	v30 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 36, 4)))
	if v30 == int32(0) {
		goto L5
	} else {
		goto L12
	}
L8:
	;
	v27 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v26)), 12, 4)))
	if v27 != int32(2) {
		v22 = v25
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
	goto L5
L12:
	;
	v33 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v15)), 252, 4)))
	if v33 == int32(0) {
		v15 = v30
		goto L3
	} else {
		goto L13
	}
L13:
	;
	goto L5
L14:
	;
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 4, 4))) = int32(8951523)
	*(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v9)), 0, 4))) = int32(8728371)
	F_my_error(m, int32(1308), int32(0), v9)
	mBase = m.M
	v50 = m.ExcPending
	if v50 != 0 {
		goto L17
	} else {
		goto L18
	}
L15:
	;
	goto L16
L16:
	;
	v52 = F__ZN3LEX13sp_exit_blockEP3THDP8sp_labelP4ItemRK25st_mysql_const_lex_string(m, l0, l1, v26, l2, l3)
	mBase = m.M
	v53 = m.ExcPending
	if v53 != 0 {
		goto L17
	} else {
		goto L19
	}
L17:
	;
	return int32(0)
L18:
	;
	v54 = int32(1)
	goto L1
L19:
	;
	v54 = v52
	goto L1
}

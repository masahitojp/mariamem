package p1

import (
	base "github.com/masahitojp/mariamem/internal/generatedgo/code/base"
	"unsafe"
)

func F__Z8is_equalPK25st_mysql_const_lex_stringS1_(m *base.Module, l0 int32, l1 int32) int32 {
	mBase := m.M
	_ = mBase
	var v5 int32
	_ = v5
	var v6 int32
	_ = v6
	var v8 int32
	_ = v8
	var v9 int32
	_ = v9
	var v15 int32
	_ = v15
	var v19 int32
	_ = v19
	var v23 int32
	_ = v23
	var v24 int32
	_ = v24
	var v25 int32
	_ = v25
	var v26 int32
	_ = v26
	var v28 int32
	_ = v28
	var v34 int32
	_ = v34
	var v37 int32
	_ = v37
	var v38 int32
	_ = v38
	var v43 int32
	_ = v43
	var v45 int32
	_ = v45
	var v47 int32
	_ = v47
	var v49 int32
	_ = v49
	var v51 int32
	_ = v51
	var v58 int32
	_ = v58
	var v61 int32
	_ = v61
	v5 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 4, 4)))
	v6 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 4, 4)))
	if v5 == v6 {
		goto L1
	} else {
		goto L2
	}
L1:
	;
	v8 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l0)), 0, 4)))
	v9 = *(*int32)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(l1)), 0, 4)))
	if v5 == int32(0) {
		goto L5
	} else {
		goto L6
	}
L2:
	;
	v61 = int32(0)
	goto L3
L3:
	;
	return v61
L4:
	;
	v61 = base.B2i32(v58 == int32(0))
	goto L3
L5:
	;
	v58 = int32(0)
	goto L4
L6:
	;
	goto L7
L7:
	;
	v15 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v8)), 0, 1))))
	if v15 == int32(0) {
		goto L9
	} else {
		goto L10
	}
L8:
	;
	v51 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v47)), 0, 1))))
	v58 = v49 - v51
	goto L4
L9:
	;
	v47 = v9
	v49 = int32(0)
	goto L8
L10:
	;
	goto L11
L11:
	;
	v19 = int32(1)
	v23 = v8 + v19
	v24 = v9
	v25 = v5 - v19
	v26 = v15
	goto L13
L12:
	;
	v47 = v43
	v49 = v45
	goto L8
L13:
	;
	v28 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v24)), 0, 1))))
	if v26 != v28 {
		v43 = v24
		v45 = v26
		goto L12
	} else {
		goto L15
	}
L14:
	;
	v43 = v37
	v45 = int32(0)
	goto L12
L15:
	;
	if v28 == int32(0) {
		v43 = v24
		v45 = v26
		goto L12
	} else {
		goto L16
	}
L16:
	;
	if v25 == int32(0) {
		v43 = v24
		v45 = v26
		goto L12
	} else {
		goto L17
	}
L17:
	;
	v34 = int32(1)
	v37 = v24 + v34
	v38 = int32(*(*uint8)(unsafe.Add(mBase, base.MemoryEA(m, uint64(uint32(v23)), 0, 1))))
	if v38 != 0 {
		v23 = v23 + v34
		v24 = v37
		v25 = v25 - v34
		v26 = v38
		goto L13
	} else {
		goto L18
	}
L18:
	;
	goto L14
}
